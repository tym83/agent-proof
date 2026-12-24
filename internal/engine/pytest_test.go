package engine_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tym83/agent-proof/internal/diff/gittest"
	"github.com/tym83/agent-proof/internal/engine"
)

// The pytest scenarios live in testdata/pytest: src/base is a small Python
// project under py/, src/<scenario> the files its head commit changes, and
// <scenario>/ the reports a real pytest wrote for it by the commands of
// pytest.yml (hack/pytest-fixtures.sh). pytest ran in py/, so the paths in
// the reports are relative to py/ and the verdict has to map them.

// pytestFiles reads the files of src/<name> into repository paths; a DELETE
// file lists paths to delete in the head commit.
func pytestFiles(t *testing.T, name string) map[string]string {
	t.Helper()
	root := os.DirFS(filepath.Join("testdata", "pytest", "src", name))
	out := map[string]string{}
	err := fs.WalkDir(root, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(root, p)
		if err != nil {
			return err
		}
		if p == "DELETE" {
			for f := range strings.FieldsSeq(string(data)) {
				out[f] = ""
			}
			return nil
		}
		out[p] = string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func pytestReport(t *testing.T, scenario, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "pytest", scenario, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TestFailBeforePytest judges bug fixes in a Python project whose tests are
// unittest classes and pytest functions: AP-TEST-006 reads the JUnit XML
// reports of the head and of the base run and the collect-only list of the
// base, as it reads go test -json for Go.
func TestFailBeforePytest(t *testing.T) {
	t.Parallel()
	cases := []struct {
		scenario string
		want     string // substring of the AP-TEST-006 message; empty: no finding
	}{
		{scenario: "fix"},
		{scenario: "weak", want: "new test TestCalc::test_add_zero passes on the base code"},
		{scenario: "notest", want: "bug fix without a new test"},
		{scenario: "rename"},
		{scenario: "unloaded", want: "new test test_mul fails on the base code only because its file does not load there"},
	}
	for _, tc := range cases {
		t.Run(tc.scenario, func(t *testing.T) {
			t.Parallel()
			out, _ := judge(t, fixture{
				bugFix: true, baseFiles: pytestFiles(t, "base"), headFiles: pytestFiles(t, tc.scenario),
				headRun:  pytestReport(t, tc.scenario, "head.xml"),
				baseRun:  pytestReport(t, tc.scenario, "base.xml"),
				baseList: pytestReport(t, tc.scenario, "base-tests.txt"),
			})
			if fs := findingsOf(out.Result.Findings, "AP-TEST-008"); len(fs) > 0 {
				t.Fatalf("the head run passes, want no AP-TEST-008 finding, got%s", describe(fs))
			}
			fs := findingsOf(out.Result.Findings, "AP-TEST-006")
			if tc.want == "" {
				if len(fs) > 0 {
					t.Fatalf("want no AP-TEST-006 finding, got%s", describe(fs))
				}
				return
			}
			if len(fs) != 1 || !strings.Contains(fs[0].Message, tc.want) {
				t.Fatalf("want one AP-TEST-006 finding with %q, got%s", tc.want, describe(fs))
			}
		})
	}
}

// TestFailBeforePytestFinding checks where the finding points: the head
// path of the test file and the pytest node id.
func TestFailBeforePytestFinding(t *testing.T) {
	t.Parallel()
	out, _ := judge(t, fixture{
		bugFix: true, baseFiles: pytestFiles(t, "base"), headFiles: pytestFiles(t, "weak"),
		headRun:  pytestReport(t, "weak", "head.xml"),
		baseRun:  pytestReport(t, "weak", "base.xml"),
		baseList: pytestReport(t, "weak", "base-tests.txt"),
	})
	fs := findingsOf(out.Result.Findings, "AP-TEST-006")
	if len(fs) != 1 {
		t.Fatalf("want one AP-TEST-006 finding, got%s", describe(fs))
	}
	f := fs[0]
	if f.File != "py/tests/test_calc.py" || f.Test != "TestCalc::test_add_zero" {
		t.Errorf("finding at %s, test %q; want py/tests/test_calc.py, TestCalc::test_add_zero", f.File, f.Test)
	}
}

// TestFailBeforePytestNeedsBaseList: without the collect-only list of the
// base the verdict cannot tell new tests from existing ones and must not
// guess.
func TestFailBeforePytestNeedsBaseList(t *testing.T) {
	t.Parallel()
	repo := gittest.New(t)
	base := repo.CommitFiles("base", merge(sampleModule, pytestFiles(t, "base")))
	head := repo.CommitFiles("head", pytestFiles(t, "fix"))
	tmp := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(tmp, name)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	_, err := engine.Run(t.Context(), engine.Options{
		Command: "verdict", Dir: repo.Dir, Base: base, Head: head, BugFix: true,
		Now: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), Version: "test",
		TestJSON:     []string{write("head.xml", pytestReport(t, "fix", "head.xml"))},
		BaseTestJSON: []string{write("base.xml", pytestReport(t, "fix", "base.xml"))},
	})
	if err == nil || !strings.Contains(err.Error(), "pytest tests in changed files") || !strings.Contains(err.Error(), "--base-test-list") {
		t.Fatalf("want an error about pytest tests naming --base-test-list, got %v", err)
	}
}

// TestPytestFailuresAndTotals: a failing pytest test is an AP-TEST-008
// finding named by its node id, and a pytest report and a Vitest report
// form one run.
func TestPytestFailuresAndTotals(t *testing.T) {
	t.Parallel()
	repo := gittest.New(t)
	baseRev := repo.CommitFiles("base", merge(sampleModule, merge(vitestBase, pytestFiles(t, "base"))))
	headRev := repo.CommitFiles("head", pytestFiles(t, "notest"))
	tmp := t.TempDir()
	// The fix scenario's base run is the head test file run against the
	// buggy code: one failing test, three passing.
	py := filepath.Join(tmp, "head.xml")
	if err := os.WriteFile(py, []byte(pytestReport(t, "fix", "base.xml")), 0o600); err != nil {
		t.Fatal(err)
	}
	vt := filepath.Join(tmp, "head.json")
	if err := os.WriteFile(vt, []byte(vitestReport(t, headRoot, sumTest, vitestCase{title: "is defined", status: "passed"})), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := engine.Run(t.Context(), engine.Options{
		Command: "verdict", Dir: repo.Dir, Base: baseRev, Head: headRev,
		Now: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), Version: "test", TestJSON: []string{py, vt},
	})
	if err != nil {
		t.Fatal(err)
	}
	fs := findingsOf(out.Result.Findings, "AP-TEST-008")
	if len(fs) != 1 || !strings.Contains(fs[0].Message, "test TestCalc::test_add failed in py/tests/test_calc.py") {
		t.Fatalf("want one AP-TEST-008 finding for TestCalc::test_add, got%s", describe(fs))
	}
	if out.Evidence.Tests == nil || out.Evidence.Tests.Passed != 4 || out.Evidence.Tests.Failed != 1 {
		t.Fatalf("evidence tests = %+v, want 4 passed (3 pytest, 1 Vitest) and 1 failed", out.Evidence.Tests)
	}
}
