package python_test

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/tym83/agent-proof/internal/lang/python"
)

func TestIsTestFile(t *testing.T) {
	t.Parallel()
	for p, want := range map[string]bool{
		"tests/test_calc.py":         true,
		"test_calc.py":               true,
		"pkg/calc_test.py":           true,
		"tests/testutils.py":         true,
		"test/sub/tests.py":          true,
		"src/tests/test_x.py":        true,
		"tests/conftest.py":          false,
		"tests/helpers.py":           false,
		"app/testing.py":             false,
		"app/contest_test.pyc":       false,
		"web/tests/sum.test.ts":      false,
		"pkg/calc/calc_test.go":      false,
		"tests/fixtures/data.json":   false,
		"latest_version.py":          false,
		"docs/test_plan.md":          false,
		"tests/data/test_sample.txt": false,
	} {
		if got := python.IsTestFile(p); got != want {
			t.Errorf("IsTestFile(%q) = %v, want %v", p, got, want)
		}
	}
}

// edgePaths are the files of testdata/edge, the project on which the
// fixture script (pytest-fixtures.sh in the repository's hack directory)
// ran pytest to write edge.xml and edge-collect.txt.
var edgePaths = map[string]bool{
	"app/__init__.py":          true,
	"app/calc.py":              true,
	"tests/base_cases.py":      true,
	"tests/test_edge.py":       true,
	"tests/test_broken.py":     true,
	"tests/test_modskip.py":    true,
	"tests/sub/nested_test.py": true,
}

func resolveEdge(p string) string {
	if edgePaths[p] {
		return p
	}
	return ""
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

type outcome struct{ File, Name, Outcome string }

func outcomes(files []python.File) []outcome {
	var out []outcome
	for _, f := range files {
		for _, tc := range f.Tests {
			out = append(out, outcome{f.Path, tc.Name, tc.Outcome})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].File != out[j].File {
			return out[i].File < out[j].File
		}
		return out[i].Name < out[j].Name
	})
	return out
}

var edgeOutcomes = []outcome{
	{"tests/sub/nested_test.py", "test_nested", python.Pass},
	{"tests/test_edge.py", "TestAdd::test_add", python.Fail},
	{"tests/test_edge.py", "TestAdd::test_inherited", python.Pass},
	{"tests/test_edge.py", "TestAdd::test_skipped", python.Skip},
	{"tests/test_edge.py", "TestAdd::test_zero", python.Pass},
	{"tests/test_edge.py", "TestClassSetup::test_a", python.Fail},
	{"tests/test_edge.py", "TestOuter::TestInner::test_deep", python.Pass},
	{"tests/test_edge.py", "test_param[1-1]", python.Pass},
	{"tests/test_edge.py", "test_param[2-x y]", python.Pass},
	{"tests/test_edge.py", "test_setup_error", python.Fail},
	{"tests/test_edge.py", "test_teardown_error", python.Fail},
	{"tests/test_edge.py", "test_xfail", python.Skip},
	{"tests/test_edge.py", "test_xpass_strict", python.Fail},
}

// TestReadJUnit reads a report that a real pytest wrote: an inherited test
// method belongs to the module that collects it, not to the one that
// defines it; errors in setup and teardown are failures; xfail is a skip; a
// file that does not import is a failed file without tests.
func TestReadJUnit(t *testing.T) {
	t.Parallel()
	data := read(t, "edge.xml")
	if !python.IsJUnit(data) {
		t.Fatal("IsJUnit(edge.xml) = false")
	}
	files, err := python.ReadJUnit(data, resolveEdge)
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(edgeOutcomes, outcomes(files)); d != "" {
		t.Errorf("outcomes (-want +got):\n%s", d)
	}
	byPath := map[string]python.File{}
	for _, f := range files {
		byPath[f.Path] = f
	}
	broken := byPath["tests/test_broken.py"]
	if !broken.Failed || len(broken.Tests) != 0 || !strings.Contains(broken.Message, "ModuleNotFoundError") {
		t.Errorf("tests/test_broken.py = %+v, want a failed file without tests and the import error", broken)
	}
	skipped := byPath["tests/test_modskip.py"]
	if !skipped.Skipped || skipped.Failed || len(skipped.Tests) != 0 {
		t.Errorf("tests/test_modskip.py = %+v, want a skipped file without tests", skipped)
	}
	if !byPath["tests/test_edge.py"].Failed || byPath["tests/sub/nested_test.py"].Failed {
		t.Error("a file with a failing test must be failed, a file with passing tests not")
	}
	for _, o := range []string{"setup failed", "teardown failed"} {
		found := false
		for _, tc := range byPath["tests/test_edge.py"].Tests {
			found = found || strings.Contains(tc.Output, o)
		}
		if !found {
			t.Errorf("no test output holds %q", o)
		}
	}
}

// TestReadJUnitWithoutFileAttribute: the xunit2 family has no file
// attribute; the file is then found from the classname alone.
func TestReadJUnitWithoutFileAttribute(t *testing.T) {
	t.Parallel()
	data := regexp.MustCompile(` file="[^"]*"`).ReplaceAll(read(t, "edge.xml"), nil)
	files, err := python.ReadJUnit(data, resolveEdge)
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff(edgeOutcomes, outcomes(files)); d != "" {
		t.Errorf("outcomes (-want +got):\n%s", d)
	}
}

// TestReadJUnitMatchesCollectOnly: the names the run reports are the names
// --collect-only lists, so the base list and the runs can be compared.
func TestReadJUnitMatchesCollectOnly(t *testing.T) {
	t.Parallel()
	listed, err := python.ReadCollectOnly(read(t, "edge-collect.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var fromList []string
	for _, l := range listed {
		fromList = append(fromList, l.File+"::"+l.Name)
	}
	var fromRun []string
	for _, o := range edgeOutcomes {
		fromRun = append(fromRun, o.File+"::"+o.Name)
	}
	sort.Strings(fromList)
	sort.Strings(fromRun)
	if d := cmp.Diff(fromRun, fromList); d != "" {
		t.Errorf("collect-only names (-run +list):\n%s", d)
	}
}

func TestReadCollectOnly(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, in string
		want     []python.ListedTest
		wantErr  bool
	}{
		{name: "empty", in: ""},
		{name: "no tests", in: "\nno tests collected in 0.00s\n"},
		{name: "summary right after", in: "no tests collected in 0.01s\n"},
		{
			name: "list then summary", in: "tests/a_test.py::TestX::test_y[1 2]\r\ntests/b_test.py::test_z\r\n\r\n2 tests collected in 0.01s\r\n",
			want: []python.ListedTest{{File: "tests/a_test.py", Name: "TestX::test_y[1 2]"}, {File: "tests/b_test.py", Name: "test_z"}},
		},
		{name: "not pytest output", in: "[{\"name\":\"x\"}]\n", wantErr: true},
		{name: "a per-file count (-qq)", in: "tests/test_a.py: 3\n", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := python.ReadCollectOnly([]byte(tc.in))
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, want error %v", err, tc.wantErr)
			}
			if d := cmp.Diff(tc.want, got); d != "" {
				t.Errorf("list (-want +got):\n%s", d)
			}
		})
	}
}

func TestReadJUnitRejects(t *testing.T) {
	t.Parallel()
	for _, in := range []string{
		`<html><body/></html>`,
		`<?xml version="1.0"?><testsuites><testsuite><testcase classname="a"/></testsuite></testsuites>`,
		`<testsuites><testsuite>`,
	} {
		if _, err := python.ReadJUnit([]byte(in), resolveEdge); err == nil {
			t.Errorf("ReadJUnit(%q): want an error", in)
		}
	}
	for _, in := range []string{`{"testResults":[]}`, `{"Action":"pass","Package":"p"}`, ""} {
		if python.IsJUnit([]byte(in)) {
			t.Errorf("IsJUnit(%q) = true", in)
		}
	}
}
