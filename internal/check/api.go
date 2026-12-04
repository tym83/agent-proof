package check

import (
	"path"
	"slices"
	"sort"

	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/lang/golang"
	"github.com/tym83/agent-proof/internal/lang/kube"
	"github.com/tym83/agent-proof/internal/report"
)

// Kinds of public API, as the report's removed[].kind names them.
const (
	apiSymbol     = "symbol"
	apiFlag       = "cli-flag"
	apiChartValue = "chart-value"
	apiCRDField   = "crd-field"
)

// apiItem is one element of the public surface.
type apiItem struct {
	Kind string
	// Name is how the report names it: package.Symbol, --flag, values key
	// or CRD field path.
	Name string
	// Aliases are other accepted spellings, such as dir.Symbol or
	// crd/version:path.
	Aliases []string
	File    string
	Line    int
}

func (a apiItem) matches(name string) bool {
	return name == a.Name || slices.Contains(a.Aliases, name)
}

// apiRemoved is AP-API-001: an exported symbol, CLI flag, chart value or CRD
// field removed without a mapping in the report. A mapping to a replacement
// counts only when the replacement exists at head; a mapping to null is a
// drop and stays a finding for the owner to approve.
func apiRemoved(in *Input) ([]finding.Finding, error) {
	removed, err := removedAPI(in)
	if err != nil {
		return nil, err
	}
	if len(removed) == 0 {
		return nil, nil
	}
	var mappings []report.Removed
	if in.Report != nil {
		mappings = in.Report.Removed
	}
	head := lazyHeadAPI{in: in}
	var out []finding.Finding
	for _, item := range removed {
		f := newFinding("AP-API-001", item.File, item.Line, item.Kind, item.Kind+" "+item.Name, item.Kind+" "+item.Name+" removed without a mapping in the report")
		f.Fix = "map it under removed: in the report to its replacement, or to null with a reason for the owner to approve"
		m, ok := findMapping(mappings, item)
		switch {
		case !ok:
		case m.Replacement == nil:
			f.Message = item.Kind + " " + item.Name + " dropped without replacement (" + m.Reason + ")"
			f.Fix = "the owner approves the drop"
		default:
			exists, err := head.has(item.Kind, *m.Replacement)
			if err != nil {
				return nil, err
			}
			if exists {
				continue
			}
			f.Message = item.Kind + " " + item.Name + " removed; its replacement " + *m.Replacement + " does not exist at head"
			f.Fix = "name a replacement that exists at head"
		}
		out = append(out, f)
	}
	return out, nil
}

func findMapping(ms []report.Removed, item apiItem) (report.Removed, bool) {
	for _, m := range ms {
		if (m.Kind == item.Kind || m.Kind == "") && item.matches(m.Name) {
			return m, true
		}
	}
	return report.Removed{}, false
}

// removedAPI compares the public surface of the changed packages, chart
// schemas and CRD files at base and head.
func removedAPI(in *Input) ([]apiItem, error) {
	dirs := map[string]bool{}
	var schemas, manifests []string
	for _, c := range in.Changes {
		for _, p := range uniq(c.Path, c.OldPath) {
			switch {
			case golang.IsSource(p) && !golang.IsTestFile(p) && !isVendored(p):
				dirs[path.Dir(p)] = true
			case kube.IsValuesSchema(p):
				schemas = append(schemas, p)
			case kube.IsManifest(p) && !isVendored(p):
				manifests = append(manifests, p)
			}
		}
	}
	var base, head []apiItem
	for _, d := range sortedSet(dirs) {
		b, err := goAPI(in.Base, d)
		if err != nil {
			return nil, err
		}
		h, err := goAPI(in.Head, d)
		if err != nil {
			return nil, err
		}
		base, head = append(base, b...), append(head, h...)
	}
	for _, rev := range []struct {
		r   *Revision
		dst *[]apiItem
	}{{in.Base, &base}, {in.Head, &head}} {
		items, err := schemaAPI(rev.r, schemas, manifests)
		if err != nil {
			return nil, err
		}
		*rev.dst = append(*rev.dst, items...)
	}
	present := map[string]int{}
	for _, h := range head {
		present[h.Kind+"\x00"+h.Name]++
	}
	var out []apiItem
	for _, b := range base {
		key := b.Kind + "\x00" + b.Name
		if present[key] > 0 {
			present[key]--
			continue
		}
		out = append(out, b)
	}
	return out, nil
}

// goAPI lists the exported symbols of a public package and the flags of any
// package in dir.
func goAPI(rev *Revision, dir string) ([]apiItem, error) {
	files, err := rev.GoSourceFiles(dir)
	if err != nil {
		return nil, err
	}
	var out []apiItem
	flags := map[string]bool{}
	for _, f := range files {
		if f.Generated {
			continue
		}
		if golang.IsPublicPackage(dir, f.Package) {
			for _, s := range f.Symbols {
				out = append(out, apiItem{
					Kind: apiSymbol, Name: f.Package + "." + s.Name,
					Aliases: []string{dir + "." + s.Name, s.Name}, File: f.Path, Line: s.Line,
				})
			}
		}
		for _, fl := range f.Flags {
			if flags[fl.Name] {
				continue
			}
			flags[fl.Name] = true
			out = append(out, apiItem{Kind: apiFlag, Name: "--" + fl.Name, Aliases: []string{fl.Name}, File: f.Path, Line: fl.Line})
		}
	}
	return out, nil
}

func schemaAPI(rev *Revision, schemas, manifests []string) ([]apiItem, error) {
	var out []apiItem
	for _, p := range schemas {
		data, ok, err := rev.Read(p)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		paths, perr := kube.ValuesPaths(data)
		if perr != nil {
			continue
		}
		for _, v := range paths {
			out = append(out, apiItem{Kind: apiChartValue, Name: v, Aliases: []string{p + ":" + v}, File: p})
		}
	}
	for _, p := range manifests {
		data, ok, err := rev.Read(p)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		for _, f := range kube.CRDFields(data) {
			out = append(out, apiItem{Kind: apiCRDField, Name: f.String(), Aliases: []string{f.Path, f.CRD + ":" + f.Path}, File: p})
		}
	}
	return out, nil
}

// lazyHeadAPI answers whether a replacement exists anywhere at head. It
// scans the whole head tree only when a mapping needs checking.
type lazyHeadAPI struct {
	in    *Input
	items []apiItem
	done  bool
}

func (l *lazyHeadAPI) has(kind, name string) (bool, error) {
	if !l.done {
		if err := l.load(); err != nil {
			return false, err
		}
	}
	for _, it := range l.items {
		if (it.Kind == kind || kind == "") && it.matches(name) {
			return true, nil
		}
	}
	return false, nil
}

func (l *lazyHeadAPI) load() error {
	dirs := map[string]bool{}
	var schemas, manifests []string
	for _, p := range l.in.Head.Paths() {
		switch {
		case isVendored(p):
		case golang.IsSource(p) && !golang.IsTestFile(p):
			dirs[path.Dir(p)] = true
		case kube.IsValuesSchema(p):
			schemas = append(schemas, p)
		case kube.IsManifest(p):
			manifests = append(manifests, p)
		}
	}
	for _, d := range sortedSet(dirs) {
		items, err := goAPI(l.in.Head, d)
		if err != nil {
			return err
		}
		l.items = append(l.items, items...)
	}
	items, err := schemaAPI(l.in.Head, schemas, manifests)
	if err != nil {
		return err
	}
	l.items = append(l.items, items...)
	l.done = true
	return nil
}

func uniq(a, b string) []string {
	if a == b {
		return []string{a}
	}
	return []string{a, b}
}

func sortedSet(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
