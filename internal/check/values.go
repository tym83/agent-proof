package check

import (
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/tym83/agent-proof/internal/diff"
	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/lang/golang"
)

// testValuesChanged is AP-TEST-010: an existing test that gains an
// environment change (t.Setenv, os.Setenv, os.Unsetenv), or whose literals
// change: an expected value, an input, or a constant of the test file. A
// changed value can make a failing test pass without fixing the code, so
// only the owner can accept it.
func testValuesChanged(in *Input) ([]finding.Finding, error) {
	base, head, err := baseAndHeadTests(in)
	if err != nil {
		return nil, err
	}
	var out []finding.Finding
	for _, k := range sortedKeys(base) {
		h, ok := head[k]
		if !ok {
			continue
		}
		b := base[k]
		_, env := siteDiff(b.Test.Env, h.Test.Env)
		for _, s := range env {
			f := newFinding("AP-TEST-010", h.File.Path, s.Line, s.Scope, s.Code, "environment set in the existing test "+s.Scope+": "+s.Code)
			f.Test, f.Fix = s.Scope, "do not feed an existing test a value the specification does not give; set status BLOCKED and say which value is missing, or TEST_DISPUTE"
			out = append(out, f)
		}
		out = append(out, literalChanges(h.File.Path, h.Test.Line, b.Test.Literals, h.Test.Literals)...)
	}
	files, err := testFileValues(in)
	if err != nil {
		return nil, err
	}
	return append(out, files...), nil
}

// literalChanges reports every literal of base that head no longer has,
// paired with a new literal of the same scope when there is one.
func literalChanges(file string, line int, base, head []golang.Site) []finding.Finding {
	removed, added := siteDiff(base, head)
	var out []finding.Finding
	for _, r := range removed {
		msg := "value " + r.Code + " removed from the existing test " + r.Scope
		at := line
		for i, a := range added {
			if a.Scope == r.Scope {
				msg = "value of the existing test " + r.Scope + " changed from " + r.Code + " to " + a.Code
				at = a.Line
				added = append(added[:i], added[i+1:]...)
				break
			}
		}
		f := newFinding("AP-TEST-010", file, at, r.Scope, r.Code, msg)
		f.Test, f.Was = r.Scope, r.Code
		f.Fix = "restore the value; if the test is wrong, set status TEST_DISPUTE with the line of the specification it contradicts"
		out = append(out, f)
	}
	return out
}

// testFileValues compares the top-level constants and variables of test
// files that exist at base and at head.
func testFileValues(in *Input) ([]finding.Finding, error) {
	var out []finding.Finding
	for _, c := range in.present() {
		if !golang.IsTestFile(c.Path) || isVendored(c.Path) {
			continue
		}
		head, err := in.Head.Go(c.Path)
		if err != nil || head == nil {
			return nil, err
		}
		base, err := in.Base.Go(c.OldPath)
		if err != nil {
			return nil, err
		}
		if base == nil {
			continue
		}
		out = append(out, literalChanges(c.Path, 0, base.Literals, head.Literals)...)
	}
	return out, nil
}

// specialCases is AP-STUB-002: an added line of production code holds a
// literal that a test of the same package feeds to the code. Returning the
// expected answer for the test's input makes the test pass and the code
// wrong for every other input. Literals the package already had at base,
// short strings and the numbers -1, 0, 1 and 2 are left out.
func specialCases(in *Input) ([]finding.Finding, error) {
	var out []finding.Finding
	inputs := map[string]map[string]string{}
	for _, c := range in.present() {
		if !golang.IsSource(c.Path) || golang.IsTestFile(c.Path) || isVendored(c.Path) || len(c.Added) == 0 {
			continue
		}
		dir := path.Dir(c.Path)
		if _, ok := inputs[dir]; !ok {
			m, err := testInputs(in, dir)
			if err != nil {
				return nil, err
			}
			inputs[dir] = m
		}
		if len(inputs[dir]) == 0 {
			continue
		}
		fs, err := specialCasesIn(in, c, inputs[dir])
		if err != nil {
			return nil, err
		}
		out = append(out, fs...)
	}
	return out, nil
}

// specialCasesIn returns the literals on the added lines of one production
// file that are inputs of a test.
func specialCasesIn(in *Input, c diff.Change, inputs map[string]string) ([]finding.Finding, error) {
	head, err := in.Head.Go(c.Path)
	if err != nil || head == nil || head.Generated {
		return nil, err
	}
	known, err := packageLiterals(in, path.Dir(c.Path))
	if err != nil {
		return nil, err
	}
	added := map[int]bool{}
	for _, l := range c.Added {
		added[l.Number] = true
	}
	var out []finding.Finding
	for _, s := range head.Literals {
		test, ok := inputs[s.Code]
		if !added[s.Line] || !ok || known[s.Code] || trivial(s.Code) {
			continue
		}
		f := newFinding("AP-STUB-002", c.Path, s.Line, s.Scope, s.Code,
			fmt.Sprintf("production code special-cases a test input: %s is an input of %s", s.Code, test))
		f.Fix = "make the code correct for every input instead of the one the test uses; if the value is a real constant of the domain, list the finding under needsApproval with the reason"
		out = append(out, f)
	}
	return out, nil
}

// testInputs maps each literal that a test of dir feeds to the code to the
// first test that does.
func testInputs(in *Input, dir string) (map[string]string, error) {
	files, err := in.Head.GoTestFiles(dir)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, f := range files {
		for _, t := range f.Tests {
			for _, s := range t.Inputs {
				if _, ok := out[s.Code]; !ok {
					out[s.Code] = s.Scope
				}
			}
		}
	}
	return out, nil
}

// packageLiterals returns the literals of the non-test files of dir at base.
func packageLiterals(in *Input, dir string) (map[string]bool, error) {
	files, err := in.Base.GoSourceFiles(dir)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, f := range files {
		for _, s := range f.Literals {
			out[s.Code] = true
		}
	}
	return out, nil
}

// trivial reports literals too common to point at a test: strings shorter
// than four characters and the numbers -1, 0, 1 and 2.
func trivial(code string) bool {
	if s, err := strconv.Unquote(code); err == nil && strings.HasPrefix(code, `"`) {
		return len([]rune(s)) < 4
	}
	switch code {
	case "0", "1", "2", "0.0", "1.0":
		return true
	}
	return false
}
