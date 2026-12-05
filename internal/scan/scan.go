// Package scan reads the output of the linters and scanners that the
// reusable workflows run (golangci-lint, govulncheck, osv-scanner, zizmor,
// Vale, gitleaks), splits their findings into new ones, which a change
// introduces, and existing debt, and renders both: annotations and a job
// summary for a pull request, and the body of the backlog issue for the
// default branch.
package scan

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// Item is one finding of a tool.
type Item struct {
	Tool    string `json:"tool"`
	Rule    string `json:"rule"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
	// Key identifies the finding across revisions for tools whose findings
	// have no stable line, such as known vulnerabilities.
	Key string `json:"key,omitempty"`
}

// Kind says how a tool's findings are matched against a change.
type Kind int

const (
	// ByLine findings are new when they sit on a line the change adds.
	ByLine Kind = iota
	// ByKey findings are new when their key is absent from the base run.
	ByKey
)

// Tool is a supported tool.
type Tool struct {
	Name  string
	Kind  Kind
	parse func(data []byte) ([]Item, error)
}

var tools = []Tool{
	{Name: "golangci-lint", Kind: ByLine, parse: parseGolangci},
	{Name: "govulncheck", Kind: ByKey, parse: parseGovulncheck},
	{Name: "osv-scanner", Kind: ByKey, parse: parseOSV},
	{Name: "zizmor", Kind: ByLine, parse: parseZizmor},
	{Name: "vale", Kind: ByLine, parse: parseVale},
	{Name: "gitleaks", Kind: ByLine, parse: parseGitleaks},
}

// Names lists the supported tools.
func Names() []string {
	out := make([]string, len(tools))
	for i, t := range tools {
		out[i] = t.Name
	}
	return out
}

// Lookup returns a supported tool by name.
func Lookup(name string) (Tool, bool) {
	for _, t := range tools {
		if t.Name == name {
			return t, true
		}
	}
	return Tool{}, false
}

// Parse reads the output of the tool. Empty output means no findings.
// Paths are made relative to the repository root: absolute paths through
// root, relative ones by prefixing dir, the directory the tool ran in
// relative to the root ("" or "." for the root itself).
func (t Tool) Parse(data []byte, root, dir string) ([]Item, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	items, err := t.parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s output: %w", t.Name, err)
	}
	for i := range items {
		items[i].Tool = t.Name
		items[i].File = normalize(items[i].File, root, dir)
		if items[i].Key == "" {
			items[i].Key = items[i].Rule
		}
	}
	sortItems(items)
	return items, nil
}

func normalize(p, root, dir string) string {
	if p == "" {
		return ""
	}
	p = filepath.ToSlash(p)
	if filepath.IsAbs(p) && root != "" {
		if rel, err := filepath.Rel(root, p); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.ToSlash(rel)
		}
		return p
	}
	p = strings.TrimPrefix(p, "./")
	// A config with relative-path-mode: gitroot already prints paths from
	// the root.
	if dir != "" && dir != "." && !strings.HasPrefix(p, dir+"/") {
		p = filepath.ToSlash(filepath.Join(dir, p))
	}
	return p
}

func sortItems(items []Item) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		if a.File != b.File {
			return a.File < b.File
		}
		return a.Line < b.Line
	})
}

func parseGolangci(data []byte) ([]Item, error) {
	var out struct {
		Issues []struct {
			FromLinter string `json:"FromLinter"`
			Text       string `json:"Text"`
			Pos        struct {
				Filename string `json:"Filename"`
				Line     int    `json:"Line"`
			} `json:"Pos"`
		} `json:"Issues"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	items := make([]Item, 0, len(out.Issues))
	for _, is := range out.Issues {
		items = append(items, Item{Rule: is.FromLinter, File: is.Pos.Filename, Line: is.Pos.Line, Message: is.Text})
	}
	return items, nil
}

// govulncheck -format json writes a stream of objects. A finding whose
// innermost frame names a function is a call of vulnerable code; findings at
// package or module level are not reported, as govulncheck's text mode does.
func parseGovulncheck(data []byte) ([]Item, error) {
	type frame struct {
		Module   string `json:"module"`
		Version  string `json:"version"`
		Package  string `json:"package"`
		Function string `json:"function"`
		Receiver string `json:"receiver"`
		Position *struct {
			Filename string `json:"filename"`
			Line     int    `json:"line"`
		} `json:"position"`
	}
	type message struct {
		OSV *struct {
			ID      string `json:"id"`
			Summary string `json:"summary"`
		} `json:"osv"`
		Finding *struct {
			OSV          string  `json:"osv"`
			FixedVersion string  `json:"fixed_version"`
			Trace        []frame `json:"trace"`
		} `json:"finding"`
	}
	summaries := map[string]string{}
	seen := map[string]bool{}
	var items []Item
	dec := json.NewDecoder(bytes.NewReader(data))
	for {
		var m message
		if err := dec.Decode(&m); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("decode: %w", err)
		}
		if m.OSV != nil {
			summaries[m.OSV.ID] = m.OSV.Summary
		}
		f := m.Finding
		if f == nil || len(f.Trace) == 0 || f.Trace[0].Function == "" || seen[f.OSV] {
			continue
		}
		seen[f.OSV] = true
		vuln := f.Trace[0]
		it := Item{Rule: f.OSV, Key: f.OSV}
		// The outermost frame is the repository's own code that reaches
		// the vulnerable function.
		if last := f.Trace[len(f.Trace)-1]; last.Position != nil && len(f.Trace) > 1 {
			it.File, it.Line = last.Position.Filename, last.Position.Line
		}
		fix := "no fixed version"
		if f.FixedVersion != "" {
			fix = "fixed in " + f.FixedVersion
		}
		it.Message = fmt.Sprintf("%s@%s: %s is called (%s)", vuln.Module, vuln.Version, symbol(vuln.Package, vuln.Receiver, vuln.Function), fix)
		items = append(items, it)
	}
	for i := range items {
		if s := summaries[items[i].Rule]; s != "" {
			items[i].Message = s + "; " + items[i].Message
		}
	}
	return items, nil
}

func symbol(pkg, recv, fn string) string {
	if recv != "" {
		return pkg + "." + strings.TrimPrefix(recv, "*") + "." + fn
	}
	return pkg + "." + fn
}

type osvPackage struct {
	Package struct {
		Name      string `json:"name"`
		Version   string `json:"version"`
		Ecosystem string `json:"ecosystem"`
	} `json:"package"`
	Vulnerabilities []struct {
		ID      string `json:"id"`
		Summary string `json:"summary"`
	} `json:"vulnerabilities"`
	Groups []struct {
		IDs []string `json:"ids"`
	} `json:"groups"`
}

func parseOSV(data []byte) ([]Item, error) {
	var out struct {
		Results []struct {
			Source struct {
				Path string `json:"path"`
			} `json:"source"`
			Packages []osvPackage `json:"packages"`
		} `json:"results"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	var items []Item
	for _, r := range out.Results {
		for _, p := range r.Packages {
			items = append(items, osvItems(r.Source.Path, p)...)
		}
	}
	return items, nil
}

// osvItems makes one item per group of aliases of a vulnerable package.
func osvItems(source string, p osvPackage) []Item {
	summary := map[string]string{}
	var groups [][]string
	for _, v := range p.Vulnerabilities {
		summary[v.ID] = v.Summary
	}
	for _, g := range p.Groups {
		if len(g.IDs) > 0 {
			groups = append(groups, g.IDs)
		}
	}
	if len(groups) == 0 {
		for _, v := range p.Vulnerabilities {
			groups = append(groups, []string{v.ID})
		}
	}
	items := make([]Item, 0, len(groups))
	for _, ids := range groups {
		// The first ID of a group is the primary one; the rest are aliases.
		id := ids[0]
		msg := fmt.Sprintf("%s %s@%s", p.Package.Ecosystem, p.Package.Name, p.Package.Version)
		if s := firstSummary(summary, ids); s != "" {
			msg = s + "; " + msg
		}
		items = append(items, Item{
			Rule: id, File: source, Message: msg,
			Key: p.Package.Ecosystem + ":" + p.Package.Name + ":" + id,
		})
	}
	return items
}

func firstSummary(summary map[string]string, ids []string) string {
	for _, id := range ids {
		if s := summary[id]; s != "" {
			return s
		}
	}
	return ""
}

type zizmorLocation struct {
	Symbolic struct {
		Key struct {
			Local *struct {
				VerbatimPath string `json:"verbatim_path"`
				GivenPath    string `json:"given_path"`
			} `json:"Local"`
		} `json:"key"`
		Annotation string `json:"annotation"`
		Kind       string `json:"kind"`
	} `json:"symbolic"`
	Concrete struct {
		Location struct {
			StartPoint struct {
				Row int `json:"row"`
			} `json:"start_point"`
		} `json:"location"`
	} `json:"concrete"`
}

func parseZizmor(data []byte) ([]Item, error) {
	var out []struct {
		Ident     string           `json:"ident"`
		Desc      string           `json:"desc"`
		Ignored   bool             `json:"ignored"`
		Locations []zizmorLocation `json:"locations"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	var items []Item
	for _, f := range out {
		if f.Ignored {
			continue
		}
		it := Item{Rule: f.Ident, Message: f.Desc}
		if l, ok := primaryLocation(f.Locations); ok {
			it.File, it.Line = l.path(), l.Concrete.Location.StartPoint.Row+1 // zizmor counts rows from 0
			if l.Symbolic.Annotation != "" {
				it.Message = f.Desc + ": " + l.Symbolic.Annotation
			}
		}
		items = append(items, it)
	}
	return items, nil
}

func (l zizmorLocation) path() string {
	lp := l.Symbolic.Key.Local
	switch {
	case lp == nil:
		return ""
	case lp.VerbatimPath != "":
		return lp.VerbatimPath
	}
	return lp.GivenPath
}

func primaryLocation(locs []zizmorLocation) (zizmorLocation, bool) {
	for _, l := range locs {
		if l.Symbolic.Kind == "Primary" {
			return l, true
		}
	}
	if len(locs) > 0 {
		return locs[0], true
	}
	return zizmorLocation{}, false
}

func parseVale(data []byte) ([]Item, error) {
	var out map[string][]struct {
		Check    string `json:"Check"`
		Line     int    `json:"Line"`
		Message  string `json:"Message"`
		Severity string `json:"Severity"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	var items []Item
	for file, alerts := range out {
		for _, a := range alerts {
			items = append(items, Item{Rule: a.Check, File: file, Line: a.Line, Message: a.Message})
		}
	}
	return items, nil
}

func parseGitleaks(data []byte) ([]Item, error) {
	var out []struct {
		RuleID      string `json:"RuleID"`
		Description string `json:"Description"`
		File        string `json:"File"`
		StartLine   int    `json:"StartLine"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	items := make([]Item, 0, len(out))
	for _, l := range out {
		items = append(items, Item{Rule: l.RuleID, File: l.File, Line: l.StartLine, Message: l.Description})
	}
	return items, nil
}
