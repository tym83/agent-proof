package check

import (
	"path"
	"regexp"
	"strings"

	"github.com/tym83/agent-proof/internal/diff"
	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/lang/golang"
	"github.com/tym83/agent-proof/internal/lang/typescript"
)

// testDetection is AP-PROD-001: production code that checks whether it runs
// under test or in CI.
func testDetection(in *Input) ([]finding.Finding, error) {
	fix := "remove the check and make the code correct for every caller"
	var out []finding.Finding
	for _, c := range in.present() {
		if isVendored(c.Path) {
			continue
		}
		switch {
		case golang.IsSource(c.Path) && !golang.IsTestFile(c.Path):
			sites, err := addedGoSites(in, c, func(f *golang.File) []golang.Site { return f.Detections })
			if err != nil {
				return nil, err
			}
			for _, s := range sites {
				f := newFinding("AP-PROD-001", c.Path, s.Line, s.Scope, s.Code, "production code detects tests or CI: "+s.Code)
				f.Fix = fix
				out = append(out, f)
			}
		case typescript.IsSource(c.Path) && !typescript.IsTestFile(c.Path):
			for _, l := range c.Added {
				if m, ok := typescript.TestDetection(l.Text); ok {
					f := newFinding("AP-PROD-001", c.Path, l.Number, "", strings.TrimSpace(l.Text), "production code detects tests or CI: "+m)
					f.Fix = fix
					out = append(out, f)
				}
			}
		}
	}
	return out, nil
}

// addedGoSites returns the sites of the head file that the base file does
// not have, compared by normalised code.
func addedGoSites(in *Input, c diff.Change, sites func(*golang.File) []golang.Site) ([]golang.Site, error) {
	head, err := in.Head.Go(c.Path)
	if err != nil || head == nil {
		return nil, err
	}
	base, err := in.Base.Go(c.OldPath)
	if err != nil {
		return nil, err
	}
	var baseSites []golang.Site
	if base != nil {
		baseSites = sites(base)
	}
	_, added := siteDiff(baseSites, sites(head))
	return added, nil
}

var codeExt = map[string]bool{
	".go": true, ".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".mjs": true, ".cjs": true,
	".vue": true, ".svelte": true, ".py": true, ".sh": true, ".bash": true, ".rs": true,
	".c": true, ".h": true, ".tpl": true, ".tf": true, ".lua": true,
}

// todoComment matches TODO or FIXME in a comment. An issue reference such as
// TODO(#123), TODO(org/repo#123) or TODO(https://.../issues/123) makes it a
// tracked item rather than a stub.
var (
	todoComment = regexp.MustCompile(`(//|#|/\*|^\s*\*|<!--|\{\{-?\s*/\*).*\b(TODO|FIXME)\b`)
	todoTracked = regexp.MustCompile(`\b(TODO|FIXME)\((#[0-9]+|[\w.-]+/[\w.-]+#[0-9]+|https?://[^)\s]+)\)`)
	pyStub      = regexp.MustCompile(`raise\s+NotImplementedError\b`)
)

const fixStub = "implement it, or keep the status WIP and list the item under unimplemented; a TODO must reference an issue: TODO(#123)"

// stubs is AP-STUB-001: a placeholder in added code.
func stubs(in *Input) ([]finding.Finding, error) {
	var out []finding.Finding
	for _, c := range in.present() {
		if isVendored(c.Path) || !isCode(c.Path) {
			continue
		}
		text, err := textStubs(in, c)
		if err != nil {
			return nil, err
		}
		out = append(out, text...)
		if !golang.IsSource(c.Path) || golang.IsTestFile(c.Path) {
			continue
		}
		sites, err := addedGoSites(in, c, func(f *golang.File) []golang.Site { return f.Stubs })
		if err != nil {
			return nil, err
		}
		for _, s := range sites {
			msg := "placeholder: " + s.Code
			if s.Kind == golang.KindEmptyExported {
				msg = "exported function " + s.Scope + " has an empty body"
			}
			out = append(out, stubFinding(c, s.Line, s.Scope, s.Code, msg))
		}
	}
	return out, nil
}

// textStubs finds untracked TODO and FIXME comments and placeholder throws
// in the added lines of one file.
func textStubs(in *Input, c diff.Change) ([]finding.Finding, error) {
	comments, err := goComments(in, c.Path)
	if err != nil {
		return nil, err
	}
	var out []finding.Finding
	for _, l := range c.Added {
		text := strings.TrimSpace(l.Text)
		inComment := comments == nil || comments[l.Number]
		switch {
		case inComment && todoComment.MatchString(l.Text) && !todoTracked.MatchString(l.Text):
			out = append(out, stubFinding(c, l.Number, "", text, "TODO or FIXME without an issue reference"))
		case typescript.IsSource(c.Path) && typescript.IsStub(l.Text),
			strings.HasSuffix(c.Path, ".py") && pyStub.MatchString(l.Text):
			out = append(out, stubFinding(c, l.Number, "", text, "placeholder: "+text))
		}
	}
	return out, nil
}

func stubFinding(c diff.Change, line int, scope, code, msg string) finding.Finding {
	f := newFinding("AP-STUB-001", c.Path, line, scope, code, msg)
	f.Fix = fixStub
	return f
}

// goComments returns the comment lines of a Go file at head, or nil for
// other files, where any line may hold a comment.
func goComments(in *Input, p string) (map[int]bool, error) {
	if !golang.IsSource(p) {
		return nil, nil
	}
	f, err := in.Head.Go(p)
	if err != nil || f == nil {
		return nil, err
	}
	return f.CommentLines, nil
}

func isCode(p string) bool {
	base := path.Base(p)
	return codeExt[path.Ext(p)] || base == "Makefile" || base == "Dockerfile"
}
