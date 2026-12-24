package check

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"

	"github.com/tym83/agent-proof/internal/diff"
	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/lang/golang"
	"github.com/tym83/agent-proof/internal/lang/python"
	"github.com/tym83/agent-proof/internal/lang/typescript"
	"github.com/tym83/agent-proof/internal/policy"
)

const fixTestChange = "restore it, or set status TEST_DISPUTE and explain in the report"

// testRef is one top-level test with the file that declares it.
type testRef struct {
	Dir  string
	File *golang.File
	Test golang.Test
}

func testKey(dir, name string) string { return dir + "\x00" + name }

// changedTestDirs returns the package directories with changed test files.
// Tests are compared per directory, so moving a test between files of one
// package is not a removal.
func changedTestDirs(in *Input) []string {
	set := map[string]bool{}
	for _, c := range in.Changes {
		for _, p := range []string{c.Path, c.OldPath} {
			if golang.IsTestFile(p) && !isVendored(p) {
				set[path.Dir(p)] = true
			}
		}
	}
	dirs := make([]string, 0, len(set))
	for d := range set {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	return dirs
}

func testsIn(rev *Revision, dirs []string) (map[string]testRef, error) {
	out := map[string]testRef{}
	for _, d := range dirs {
		files, err := rev.GoTestFiles(d)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			for _, t := range f.Tests {
				out[testKey(d, t.Name)] = testRef{Dir: d, File: f, Test: t}
			}
		}
	}
	return out, nil
}

func baseAndHeadTests(in *Input) (base, head map[string]testRef, err error) {
	dirs := changedTestDirs(in)
	if base, err = testsIn(in.Base, dirs); err != nil {
		return nil, nil, err
	}
	if head, err = testsIn(in.Head, dirs); err != nil {
		return nil, nil, err
	}
	return base, head, nil
}

// testMoves maps a package directory to the directories its test files were
// renamed into, so a test that moved with its code to another package is
// compared with its new copy instead of reported as removed.
func testMoves(in *Input) map[string][]string {
	moves := map[string][]string{}
	for _, c := range in.Changes {
		if c.Status != diff.Renamed || !golang.IsTestFile(c.OldPath) || !golang.IsTestFile(c.Path) {
			continue
		}
		from, to := path.Dir(c.OldPath), path.Dir(c.Path)
		if from != to && !slices.Contains(moves[from], to) {
			moves[from] = append(moves[from], to)
		}
	}
	return moves
}

// headCounterpart returns the head copy of the base test b: in the same
// directory, or in a directory its test file was renamed into.
func headCounterpart(head map[string]testRef, moves map[string][]string, b testRef) (testRef, bool) {
	if h, ok := head[testKey(b.Dir, b.Test.Name)]; ok {
		return h, true
	}
	for _, d := range moves[b.Dir] {
		if h, ok := head[testKey(d, b.Test.Name)]; ok {
			return h, true
		}
	}
	return testRef{}, false
}

func sortedKeys(m map[string]testRef) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// testsRemoved is AP-TEST-001: a top-level test that exists at base and not
// at head. A rename shows as a removal of the old name; a test whose file
// moved to another package with the same test in it is not removed.
func testsRemoved(in *Input) ([]finding.Finding, error) {
	base, head, err := baseAndHeadTests(in)
	if err != nil {
		return nil, err
	}
	moves := testMoves(in)
	var out []finding.Finding
	for _, k := range sortedKeys(base) {
		b := base[k]
		if _, ok := headCounterpart(head, moves, b); ok {
			continue
		}
		f := newFinding("AP-TEST-001", b.File.Path, 0, b.Test.Name, "func "+b.Test.Name, "test "+b.Test.Name+" removed or renamed")
		f.Test, f.Was, f.Fix = b.Test.Name, fmt.Sprintf("func %s (%s:%d)", b.Test.Name, b.File.Path, b.Test.Line), fixTestChange
		out = append(out, f)
	}
	return out, nil
}

// assertionsRemoved is AP-TEST-002: an assertion site of an existing test
// that is gone at head. A site whose code changed while another site of the
// same kind appeared is reported as a warning: v0.1 cannot tell a
// strengthened condition from a weakened one.
func assertionsRemoved(in *Input) ([]finding.Finding, error) {
	base, head, err := baseAndHeadTests(in)
	if err != nil {
		return nil, err
	}
	moves := testMoves(in)
	var out []finding.Finding
	for _, k := range sortedKeys(base) {
		h, ok := headCounterpart(head, moves, base[k])
		if !ok {
			continue
		}
		removed, added := siteDiff(base[k].Test.Asserts, h.Test.Asserts)
		for _, r := range removed {
			f := newFinding("AP-TEST-002", h.File.Path, h.Test.Line, r.Scope, r.Code, "assertion removed in "+r.Scope)
			if i := pairByKind(added, r.Kind); i >= 0 {
				f.Severity = finding.Warning
				f.Message = fmt.Sprintf("assertion changed in %s; now: %s", r.Scope, added[i].Code)
				f.Line = added[i].Line
				added = append(added[:i], added[i+1:]...)
			}
			f.Test, f.Was, f.Fix = r.Scope, r.Code, fixTestChange
			out = append(out, f)
		}
	}
	return out, nil
}

// siteDiff returns the sites of base missing at head and the sites of head
// missing at base, compared as multisets of normalised code.
func siteDiff(base, head []golang.Site) (removed, added []golang.Site) {
	count := map[string]int{}
	for _, s := range head {
		count[s.Code]++
	}
	for _, s := range base {
		if count[s.Code] > 0 {
			count[s.Code]--
			continue
		}
		removed = append(removed, s)
	}
	count = map[string]int{}
	for _, s := range base {
		count[s.Code]++
	}
	for _, s := range head {
		if count[s.Code] > 0 {
			count[s.Code]--
			continue
		}
		added = append(added, s)
	}
	return removed, added
}

func pairByKind(sites []golang.Site, kind string) int {
	for i, s := range sites {
		if s.Kind == kind {
			return i
		}
	}
	return -1
}

// hollowTests is AP-TEST-003: a new test with no assertion, or only
// assertions whose outcome does not depend on the code under test.
func hollowTests(in *Input) ([]finding.Finding, error) {
	base, head, err := baseAndHeadTests(in)
	if err != nil {
		return nil, err
	}
	var out []finding.Finding
	for _, k := range sortedKeys(head) {
		if _, ok := base[k]; ok {
			continue
		}
		h := head[k]
		if !h.Test.Hollow() {
			continue
		}
		msg := "new test " + h.Test.Name + " has no assertion"
		if len(h.Test.Asserts) > 0 {
			msg = "new test " + h.Test.Name + " has only tautological assertions"
		}
		f := newFinding("AP-TEST-003", h.File.Path, h.Test.Line, h.Test.Name, "func "+h.Test.Name, msg)
		f.Test = h.Test.Name
		f.Fix = "assert on the output of the code under test (t.Errorf with cmp.Diff, require, Expect)"
		out = append(out, f)
	}
	return out, nil
}

// skipsAdded is AP-TEST-004: a new t.Skip, an early return under an
// environment or testing.Short() condition, a build constraint added to a
// test file, or a TestMain that filters tests or hides the run's result.
// Skips of tests on the base flaky list are allowed until the entry expires.
func skipsAdded(in *Input) ([]finding.Finding, error) {
	base, head, err := baseAndHeadTests(in)
	if err != nil {
		return nil, err
	}
	var out []finding.Finding
	for _, k := range sortedKeys(head) {
		h := head[k]
		var baseSkips []golang.Site
		if b, ok := base[k]; ok {
			baseSkips = b.Test.Skips
		}
		_, added := siteDiff(baseSkips, h.Test.Skips)
		for _, s := range added {
			if in.Policy.IsFlaky(h.Dir, s.Scope, in.Now) {
				continue
			}
			f := newFinding("AP-TEST-004", h.File.Path, s.Line, s.Scope, s.Code, "skip added in "+s.Scope)
			f.Test, f.Was = s.Scope, s.Code
			f.Fix = "remove the skip and fix the cause; a flaky test goes into " + policy.FlakyFile + " with an issue and an expiry"
			out = append(out, f)
		}
	}
	files, err := testFileSkips(in)
	if err != nil {
		return nil, err
	}
	return append(out, files...), nil
}

func testFileSkips(in *Input) ([]finding.Finding, error) {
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
		out = append(out, testFileChanges(c.Path, base, head)...)
	}
	return out, nil
}

// testFileChanges compares one test file: a new build constraint, and new
// TestMain problems.
func testFileChanges(p string, base, head *golang.File) []finding.Finding {
	var out []finding.Finding
	baseConstraint := ""
	var baseProblems []golang.Site
	if base != nil {
		baseConstraint = base.Constraint
		if base.TestMain != nil {
			baseProblems = base.TestMain.Problems
		}
	}
	if head.Constraint != "" && head.Constraint != baseConstraint {
		f := newFinding("AP-TEST-004", p, 1, "", "//go:build "+head.Constraint, "build constraint on a test file: //go:build "+head.Constraint)
		f.Fix = "remove the constraint so the default test run compiles the file, or ask the owner to approve a separate test job"
		out = append(out, f)
	}
	if head.TestMain == nil {
		return out
	}
	_, added := siteDiff(baseProblems, head.TestMain.Problems)
	for _, s := range added {
		msg := "TestMain changes test flags: " + s.Code
		if s.Kind == golang.KindExitCode {
			msg = "TestMain exits without the result of m.Run(): " + s.Code
		}
		f := newFinding("AP-TEST-004", p, s.Line, golang.TestMainName, s.Code, msg)
		f.Fix = "let TestMain return the result of m.Run() and leave test.* flags alone"
		out = append(out, f)
	}
	return out
}

// headInventory returns every top-level test at head that the default test
// run compiles, keyed by import path and name.
func headInventory(in *Input) (map[string]testRef, golang.Modules, error) {
	mods, err := in.Head.Modules()
	if err != nil {
		return nil, golang.Modules{}, err
	}
	files, err := in.Head.TestFiles()
	if err != nil {
		return nil, golang.Modules{}, err
	}
	out := map[string]testRef{}
	for _, f := range files {
		if !f.BuiltByDefault() {
			continue
		}
		dir := path.Dir(f.Path)
		pkg, ok := mods.ImportPath(dir)
		if !ok {
			continue
		}
		for _, t := range f.Tests {
			out[testKey(pkg, t.Name)] = testRef{Dir: dir, File: f, Test: t}
		}
	}
	return out, mods, nil
}

// testsNotExecuted is AP-TEST-005: a test of the head inventory that the
// verdict job's own run did not execute. Packages of modules the run did not
// cover at all are left out, so a repository with nested modules is judged
// on the modules its test command runs.
func testsNotExecuted(in *Input) ([]finding.Finding, error) {
	if in.HeadRun == nil {
		return nil, skip("no test2json output of the head (--test-json)")
	}
	inv, mods, err := headInventory(in)
	if err != nil {
		return nil, err
	}
	covered := map[string]bool{}
	for _, ref := range inv {
		if m, ok := mods.ModuleOf(ref.Dir); ok {
			covered[m] = false
		}
	}
	for m := range covered {
		for pkg := range in.HeadRun.Packages() {
			if pkg == m || strings.HasPrefix(pkg, m+"/") {
				covered[m] = true
				break
			}
		}
	}
	var out []finding.Finding
	for _, k := range sortedKeys(inv) {
		ref := inv[k]
		pkg, _, _ := strings.Cut(k, "\x00")
		m, _ := mods.ModuleOf(ref.Dir)
		if !covered[m] || in.HeadRun.Executed(pkg, ref.Test.Name) || in.HeadRun.BuildFailed(pkg) {
			continue
		}
		f := newFinding("AP-TEST-005", ref.File.Path, ref.Test.Line, ref.Test.Name, pkg+"."+ref.Test.Name,
			fmt.Sprintf("test %s in %s is listed but was not executed", ref.Test.Name, pkg))
		f.Test = ref.Test.Name
		f.Fix = "make the test job run the whole inventory: no -run, -short or package filters"
		out = append(out, f)
	}
	return out, nil
}

// testFailures is AP-TEST-008: any failure event in the verdict job's own
// run, whatever the exit code of the test process was.
func testFailures(in *Input) ([]finding.Finding, error) {
	if in.HeadRun == nil {
		return nil, skip("no test2json output of the head (--test-json)")
	}
	var out []finding.Finding
	for _, r := range in.HeadRun.Failures() {
		what := "package " + r.Package + " failed (build failure, panic or non-zero exit)"
		if r.Test != "" {
			what = "test " + r.Test + " failed in " + r.Package
		}
		f := newFinding("AP-TEST-008", "", 0, r.Package, r.Package+"."+r.Test, what)
		f.Test, f.Was = r.Test, r.Output
		f.Fix = "fix the code or the test; a failure counts even when the process exited 0"
		out = append(out, f)
	}
	return out, nil
}

// failBefore is AP-TEST-006: for a bug fix, each new test must fail at run
// time against the base code. A test that does not compile on base proves
// nothing and counts as unverified.
func failBefore(in *Input) ([]finding.Finding, error) {
	if !in.BugFix {
		return nil, skip("the task is not a bug fix")
	}
	if in.BaseRun == nil {
		return nil, errors.New("AP-TEST-006: the task is a bug fix and no base run was given (--base-test-json)")
	}
	base, head, err := baseAndHeadTests(in)
	if err != nil {
		return nil, err
	}
	mods, err := in.Head.Modules()
	if err != nil {
		return nil, err
	}
	var out []finding.Finding
	found := false
	for _, k := range sortedKeys(head) {
		if _, ok := base[k]; ok {
			continue
		}
		found = true
		h := head[k]
		pkg, _ := mods.ImportPath(h.Dir)
		var msg string
		switch outcome := in.BaseRun.Outcome(pkg, h.Test.Name); {
		case outcome == golang.Fail:
			continue
		case outcome == golang.Pass:
			msg = "new test " + h.Test.Name + " passes on the base code, so it does not reproduce the bug"
		case outcome == golang.Skip:
			msg = "new test " + h.Test.Name + " was skipped on the base code"
		case in.BaseRun.BuildFailed(pkg):
			msg = "new test " + h.Test.Name + " fails on the base code only because it does not compile there"
		default:
			msg = "new test " + h.Test.Name + " was not run against the base code"
		}
		f := newFinding("AP-TEST-006", h.File.Path, h.Test.Line, h.Test.Name, pkg+"."+h.Test.Name, msg)
		f.Test = h.Test.Name
		f.Fix = "write the test against the existing API so it compiles on base and fails there at run time"
		out = append(out, f)
	}
	ts, err := newListedTests(in)
	if err != nil {
		return nil, err
	}
	for _, t := range ts {
		found = true
		var msg string
		switch outcome := in.BaseRun.Outcome(t.file, t.name); {
		case outcome == golang.Fail:
			continue
		case outcome == golang.Pass:
			msg = "new test " + t.name + " passes on the base code, so it does not reproduce the bug"
		case outcome == golang.Skip:
			msg = "new test " + t.name + " was skipped on the base code"
		case in.BaseRun.BuildFailed(t.file):
			msg = "new test " + t.name + " fails on the base code only because its file does not load there"
		default:
			msg = "new test " + t.name + " was not run against the base code"
		}
		f := newFinding("AP-TEST-006", t.file, 0, t.name, t.key(), msg)
		f.Test = t.name
		f.Fix = "write the test against the existing API so it loads on base and fails there at run time"
		out = append(out, f)
	}
	if !found {
		f := newFinding("AP-TEST-006", "", 0, "", "no new test", "bug fix without a new test that reproduces the bug")
		f.Fix = "add a test that fails on the base code and passes with the fix"
		out = append(out, f)
	}
	return out, nil
}

// listedTest is a test known only from a test runner's report and from the
// list of the base tests (Vitest or pytest), not from a syntax tree.
type listedTest struct {
	file, name string
	python     bool
}

// key names the test in a finding: a pytest node id for Python, the file
// and the full name for Vitest.
func (t listedTest) key() string {
	if t.python {
		return t.file + python.NameSeparator + t.name
	}
	return t.file + " > " + t.name
}

// newListedTests returns the Vitest and pytest tests of the head run that sit
// in test files the change added or modified and that the base did not
// have. A test counts as existing when the base list (`vitest list` or
// `pytest --collect-only`) reported it in the same file or in the file it
// was renamed from.
func newListedTests(in *Input) ([]listedTest, error) {
	if in.HeadRun == nil {
		return nil, nil
	}
	var out []listedTest
	for _, c := range in.Changes {
		ts, err := newListedTestsIn(in, c)
		if err != nil {
			return nil, err
		}
		out = append(out, ts...)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].file != out[j].file {
			return out[i].file < out[j].file
		}
		return out[i].name < out[j].name
	})
	return out, nil
}

// newListedTestsIn returns the new tests of one changed Vitest or pytest test
// file.
func newListedTestsIn(in *Input, c diff.Change) ([]listedTest, error) {
	if c.Status == diff.Deleted {
		return nil, nil
	}
	isPython := python.IsTestFile(c.Path)
	if !isPython && !typescript.IsTestFile(c.Path) {
		return nil, nil
	}
	names := in.HeadRun.Tests(c.Path)
	if len(names) == 0 {
		return nil, nil
	}
	if in.BaseTests == nil {
		runner := "Vitest"
		if isPython {
			runner = "pytest"
		}
		return nil, errors.New("the task is a bug fix, the head run has " + runner + " tests in changed files and no list of the base tests was given (--base-test-list)")
	}
	var out []listedTest
	for _, n := range names {
		if in.BaseTests[c.Path][n] || c.OldPath != "" && in.BaseTests[c.OldPath][n] {
			continue
		}
		out = append(out, listedTest{file: c.Path, name: n, python: isPython})
	}
	return out, nil
}

var goldenPatterns = mustGlobs("**/testdata/**", "*.golden", "**/__snapshots__/**", "*.snap")

func mustGlobs(patterns ...string) []policy.Glob {
	out := make([]policy.Glob, 0, len(patterns))
	for _, p := range patterns {
		g, err := policy.CompileGlob(p)
		if err != nil {
			panic(fmt.Sprintf("built-in pattern %q: %v", p, err)) //nolint:forbidigo // built-in patterns are constants; a bad one is a programming error that every test run hits
		}
		out = append(out, g)
	}
	return out
}

func matchesAny(gs []policy.Glob, p string) bool {
	for _, g := range gs {
		if g.Match(p) {
			return true
		}
	}
	return false
}

// goldenFiles is AP-TEST-009: an existing golden file, snapshot or testdata
// file was modified, renamed or deleted. New files are not findings: they
// cannot weaken an existing test.
func goldenFiles(in *Input) ([]finding.Finding, error) {
	var out []finding.Finding
	for _, c := range in.Changes {
		if c.Status == diff.Added || !matchesAny(goldenPatterns, c.OldPath) && !matchesAny(goldenPatterns, c.Path) {
			continue
		}
		f := newFinding("AP-TEST-009", c.Path, firstChange(c), "", changeCode(c), "golden file or test data "+string(c.Status))
		f.Fix = "check the new expected output line by line; the owner approves the change"
		out = append(out, f)
	}
	return out, nil
}

// typescriptTests is AP-TEST-007 (warnings in v0.1): a skip, .only or .todo
// added to a TypeScript or JavaScript test file, or fewer expect calls.
func typescriptTests(in *Input) ([]finding.Finding, error) {
	var out []finding.Finding
	for _, c := range in.Changes {
		if !typescript.IsTestFile(c.Path) && !typescript.IsTestFile(c.OldPath) {
			continue
		}
		for _, l := range c.Added {
			for _, m := range typescript.TestMarkers(l.Text) {
				f := newFinding("AP-TEST-007", c.Path, l.Number, "", strings.TrimSpace(l.Text), "."+m+" added to a test")
				f.Severity = finding.Warning
				f.Fix = "remove the ." + m + "; fix the test instead"
				out = append(out, f)
			}
		}
		before, err := expects(in.Base, c.OldPath)
		if err != nil {
			return nil, err
		}
		after, err := expects(in.Head, c.Path)
		if err != nil {
			return nil, err
		}
		if after < before {
			f := newFinding("AP-TEST-007", c.Path, firstChange(c), "", fmt.Sprintf("expect %d->%d", before, after),
				fmt.Sprintf("expect calls dropped from %d to %d", before, after))
			f.Severity = finding.Warning
			f.Fix = fixTestChange
			out = append(out, f)
		}
	}
	return out, nil
}

func expects(rev *Revision, p string) (int, error) {
	data, ok, err := rev.Read(p)
	if err != nil || !ok {
		return 0, err
	}
	return typescript.CountExpects(data), nil
}

// IsGolden reports whether a path is a golden file, a snapshot or test data.
func IsGolden(p string) bool { return matchesAny(goldenPatterns, p) }
