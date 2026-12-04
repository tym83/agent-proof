package golang_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/tym83/agent-proof/internal/lang/golang"
)

const sampleTest = `package x_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	. "github.com/onsi/gomega"
)

func TestTable(t *testing.T) {
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, f(tc.in))
		})
	}
	t.Run("literal name", func(t *testing.T) {
		if got := f(1); got != 2 {
			t.Errorf("f(1) = %d", got)
		}
	})
}

func TestTautology(t *testing.T) {
	assert.True(t, true)
	require.Equal(t, 1, 1)
	Expect(true).To(BeTrue())
}

func TestHelper(t *testing.T) {
	check(t, f(1))
}

func TestSkips(t *testing.T) {
	if os.Getenv("CLUSTER") == "" {
		return
	}
	if testing.Short() {
		t.Skip("short")
	}
	g := NewWithT(t)
	g.Expect(f(1)).To(Equal(2))
}

func FuzzF(f *testing.F) {
	f.Fuzz(func(t *testing.T, n int) {
		if f2(n) < 0 {
			t.Fatal("negative")
		}
	})
}

func helper() {}
`

func testByName(f *golang.File, name string) golang.Test {
	for _, t := range f.Tests {
		if t.Name == name {
			return t
		}
	}
	return golang.Test{}
}

func TestAnalyzeTests(t *testing.T) {
	t.Parallel()
	f, err := golang.Analyze("x/x_test.go", []byte(sampleTest))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tt := range f.Tests {
		names = append(names, tt.Name)
	}
	if d := cmp.Diff([]string{"TestTable", "TestTautology", "TestHelper", "TestSkips", "FuzzF"}, names); d != "" {
		t.Errorf("tests (-want +got):\n%s", d)
	}

	table := testByName(f, "TestTable")
	var scopes []string
	for _, a := range table.Asserts {
		scopes = append(scopes, a.Scope+" "+a.Kind)
	}
	if d := cmp.Diff([]string{"TestTable/* testify", "TestTable/literal_name t.fail"}, scopes); d != "" {
		t.Errorf("TestTable asserts (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{"TestTable/literal_name"}, table.Subtests); d != "" {
		t.Errorf("subtests (-want +got):\n%s", d)
	}
	if len(table.Asserts) == 2 && !strings.Contains(table.Asserts[1].Code, "got != 2") {
		t.Errorf("t.Errorf site does not include its if condition: %q", table.Asserts[1].Code)
	}

	if taut := testByName(f, "TestTautology"); !taut.Hollow() {
		t.Errorf("TestTautology is not hollow: %+v", taut.Asserts)
	}
	if testByName(f, "TestHelper").Hollow() {
		t.Error("a helper that receives t counts as an assertion")
	}
	if testByName(f, "FuzzF").Hollow() {
		t.Error("FuzzF assertions inside f.Fuzz not found")
	}

	skips := testByName(f, "TestSkips")
	var kinds []string
	for _, s := range skips.Skips {
		kinds = append(kinds, s.Kind)
	}
	if d := cmp.Diff([]string{golang.KindEarlyReturn, golang.KindSkip}, kinds); d != "" {
		t.Errorf("skips (-want +got):\n%s", d)
	}
	if skips.Hollow() {
		t.Error("g.Expect through NewWithT not counted")
	}
}

func TestAnalyzeTestMain(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		body string
		want []string
	}{
		"passes the result":   {"os.Exit(m.Run())", nil},
		"through a variable":  {"code := m.Run()\n\tos.Exit(code)", nil},
		"swallows the result": {"m.Run()\n\tos.Exit(0)", []string{golang.KindExitCode}},
		"filters the run":     {"flag.Set(\"test.run\", \"X\")\n\tos.Exit(m.Run())", []string{golang.KindRunFilter}},
	}
	for name, tc := range tests {
		src := "package x\n\nimport (\n\t\"flag\"\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) {\n\t" + tc.body + "\n}\n"
		f, err := golang.Analyze("x_test.go", []byte(src))
		if err != nil {
			t.Fatal(err)
		}
		if f.TestMain == nil {
			t.Fatalf("%s: TestMain not found", name)
		}
		var kinds []string
		for _, p := range f.TestMain.Problems {
			kinds = append(kinds, p.Kind)
		}
		if d := cmp.Diff(tc.want, kinds); d != "" {
			t.Errorf("%s: problems (-want +got):\n%s", name, d)
		}
	}
}

func TestAnalyzeSource(t *testing.T) {
	t.Parallel()
	src := `package lib

import (
	"errors"
	"flag"
	"os"
	"testing"

	"github.com/spf13/cobra"
)

// URL is the default.
const URL = "x"

// Client talks to the API.
type Client struct {
	Addr string
	conn int
}

// Do sends a request.
func (c *Client) Do() error { return errors.New("not implemented") }

// Noop does nothing on purpose.
func Noop() {
	// Kept for API compatibility.
}

// Empty is a stub.
func Empty() {}

func detect() bool {
	if testing.Testing() || os.Getenv("GITHUB_ACTIONS") != "" {
		return true
	}
	return flag.Lookup("test.v") != nil
}

func flags(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&addr, "addr", "a", "", "address")
	cmd.PersistentFlags().Bool("verbose", false, "")
	fs := flag.NewFlagSet("x", flag.ContinueOnError)
	fs.Int("retries", 3, "")
}
`
	f, err := golang.Analyze("pkg/lib/lib.go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var symbols, flags, stubs, detections []string
	for _, s := range f.Symbols {
		symbols = append(symbols, s.Name)
	}
	for _, fl := range f.Flags {
		flags = append(flags, fl.Name)
	}
	for _, s := range f.Stubs {
		stubs = append(stubs, s.Kind+" "+s.Scope)
	}
	for _, s := range f.Detections {
		detections = append(detections, s.Kind)
	}
	if d := cmp.Diff([]string{"URL", "Client", "Client.Addr", "Client.Do", "Noop", "Empty"}, symbols); d != "" {
		t.Errorf("symbols (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{"addr", "verbose", "retries"}, flags); d != "" {
		t.Errorf("flags (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{golang.KindNotImplemented + " Client.Do", golang.KindEmptyExported + " Empty"}, stubs); d != "" {
		t.Errorf("stubs (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{golang.KindTestingTesting, golang.KindCIEnv, golang.KindTestFlag}, detections); d != "" {
		t.Errorf("detections (-want +got):\n%s", d)
	}
}

func TestBuiltByDefault(t *testing.T) {
	t.Parallel()
	tests := []struct {
		path, expr string
		want       bool
	}{
		{"a_test.go", "", true},
		{"a_windows_test.go", "", false},
		{"a_linux_arm64_test.go", "", false},
		{"a_linux_amd64_test.go", "", true},
		{"a_test.go", "integration", false},
		{"a_test.go", "!windows", true},
		{"a_test.go", "go1.21", true},
		{"a_test.go", "go1.99", false},
		{"a_test.go", "linux && cgo", true},
	}
	for _, tc := range tests {
		if got := golang.BuiltByDefault(tc.path, tc.expr); got != tc.want {
			t.Errorf("BuiltByDefault(%q, %q) = %v, want %v", tc.path, tc.expr, got, tc.want)
		}
	}
}

func TestSuppressionProblem(t *testing.T) {
	t.Parallel()
	for line, bad := range map[string]bool{
		"x() //nolint":               true,
		"x() //nolint:all // legacy": true,
		"x() //nolint:errcheck":      true,
		"x() //nolint:errcheck // the close error is irrelevant": false,
		"x() // no directive here":                               false,
	} {
		if got := golang.SuppressionProblem(line) != ""; got != bad {
			t.Errorf("SuppressionProblem(%q) reports %v, want %v", line, got, bad)
		}
	}
}

func TestReadTestRun(t *testing.T) {
	t.Parallel()
	out := `go: downloading example.com/x v1.0.0
{"Action":"run","Package":"m/a","Test":"TestPass"}
{"Action":"pass","Package":"m/a","Test":"TestPass"}
{"Action":"run","Package":"m/a","Test":"TestFail"}
{"Action":"output","Package":"m/a","Test":"TestFail","Output":"boom\n"}
{"Action":"fail","Package":"m/a","Test":"TestFail"}
{"Action":"run","Package":"m/a","Test":"TestSkip"}
{"Action":"skip","Package":"m/a","Test":"TestSkip"}
{"Action":"run","Package":"m/a","Test":"TestPanics"}
{"Action":"fail","Package":"m/a"}
# m/b
{"ImportPath":"m/b [m/b.test]","Action":"build-fail"}
{"Action":"fail","Package":"m/b","FailedBuild":"m/b [m/b.test]"}
`
	run, err := golang.ReadTestRun(strings.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	if run.Ignored != 2 {
		t.Errorf("Ignored = %d, want 2", run.Ignored)
	}
	for test, want := range map[string]string{"TestPass": golang.Pass, "TestFail": golang.Fail, "TestSkip": golang.Skip, "TestPanics": golang.Fail, "TestMissing": ""} {
		if got := run.Outcome("m/a", test); got != want {
			t.Errorf("Outcome(%s) = %q, want %q", test, got, want)
		}
	}
	if !run.ExecutedAnywhere("TestPanics") || run.ExecutedAnywhere("TestMissing") || run.ExecutedAnywhere("Pass") {
		t.Errorf("ExecutedAnywhere matches only whole test names that ran")
	}
	if !run.Executed("m/a", "TestPanics") || run.Executed("m/a", "TestMissing") {
		t.Error("Executed is wrong for a started test or a missing one")
	}
	if !run.BuildFailed("m/b") || run.BuildFailed("m/a") {
		t.Error("BuildFailed is wrong")
	}
	passed, failed, skipped := run.Counts()
	if passed != 1 || failed != 2 || skipped != 1 {
		t.Errorf("Counts = %d, %d, %d; want 1, 2, 1", passed, failed, skipped)
	}
	var failures []string
	for _, f := range run.Failures() {
		failures = append(failures, f.Package+" "+f.Test)
	}
	if d := cmp.Diff([]string{"m/a TestFail", "m/a TestPanics", "m/b "}, failures); d != "" {
		t.Errorf("failures (-want +got):\n%s", d)
	}
}

func TestAnalyzeValues(t *testing.T) {
	t.Parallel()
	src := `package x

import (
	"fmt"
	"os"
	"testing"
)

const vector = "abcdef"

func TestValues(t *testing.T) {
	t.Setenv("KEY", "made-up")
	os.Setenv("MODE", "x")
	cases := []struct {
		in   string
		want int
		name string
	}{{in: "table-input", want: 42, name: "case name"}}
	t.Run("subtest name", func(t *testing.T) {
		got := Parse([]byte(` + "`raw input`" + `), 7)
		if got != 99 {
			t.Errorf("Parse = %d, want %d", got, 99)
		}
		_ = fmt.Sprintf("message %d", 5)
	})
	_ = cases
}
`
	f, err := golang.Analyze("x_test.go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	codes := func(sites []golang.Site) []string {
		var out []string
		for _, s := range sites {
			out = append(out, s.Code)
		}
		return out
	}
	tst := f.Tests[0]
	if d := cmp.Diff([]string{`t.Setenv("KEY", "made-up")`, `os.Setenv("MODE", "x")`}, codes(tst.Env)); d != "" {
		t.Errorf("env (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{`"table-input"`, `"raw input"`, "7"}, codes(tst.Inputs)); d != "" {
		t.Errorf("inputs (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{`"table-input"`, "42", `"case name"`, `"raw input"`, "7", "99"}, codes(tst.Literals)); d != "" {
		t.Errorf("literals (-want +got):\n%s", d)
	}
	if d := cmp.Diff([]string{`"abcdef"`}, codes(f.Literals)); d != "" {
		t.Errorf("file literals (-want +got):\n%s", d)
	}
}
