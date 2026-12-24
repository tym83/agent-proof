package policy_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/tym83/agent-proof/internal/policy"
)

func TestGlob(t *testing.T) {
	t.Parallel()
	tests := []struct {
		pattern string
		match   []string
		miss    []string
	}{
		{"Makefile", []string{"Makefile", "a/b/Makefile"}, []string{"Makefile.bak", "src/xMakefile"}},
		{"*.golden", []string{"x.golden", "a/b/x.golden"}, []string{"x.golden.txt"}},
		{"/hack/e2e/**", []string{"hack/e2e/run.sh", "hack/e2e/a/b"}, []string{"x/hack/e2e/run.sh"}},
		{"hack/*.sh", []string{"hack/a.sh"}, []string{"hack/a/b.sh", "x/hack/a.sh"}},
		{"test/", []string{"test/a", "test/a/b.go"}, []string{"x/test/a", "testx/a"}},
		{"**/testutil/**", []string{"testutil/a.go", "internal/testutil/a.go"}, []string{"internal/testutils/a.go"}},
		{".github/**", []string{".github/workflows/ci.yml"}, []string{"docs/.github/x"}},
		{"/.agent-proof.yaml", []string{".agent-proof.yaml"}, []string{"a/.agent-proof.yaml"}},
		{"/Makefile", []string{"Makefile"}, []string{"a/Makefile"}},
	}
	for _, tc := range tests {
		g, err := policy.CompileGlob(tc.pattern)
		if err != nil {
			t.Fatalf("CompileGlob(%q): %v", tc.pattern, err)
		}
		for _, p := range tc.match {
			if !g.Match(p) {
				t.Errorf("%q does not match %q", tc.pattern, p)
			}
		}
		for _, p := range tc.miss {
			if g.Match(p) {
				t.Errorf("%q matches %q", tc.pattern, p)
			}
		}
	}
	for _, bad := range []string{"", "  ", "a/[b"} {
		if _, err := policy.CompileGlob(bad); err == nil {
			t.Errorf("CompileGlob(%q) accepted a bad pattern", bad)
		}
	}
}

func TestParseRejectsInvalidConfig(t *testing.T) {
	t.Parallel()
	for name, doc := range map[string]string{
		"wrong apiVersion": "apiVersion: v1\nkind: Project\n",
		"unknown key":      "apiVersion: agent-proof.dev/v1alpha1\nkind: Project\nskipTests: true\n",
		"string approver":  "apiVersion: agent-proof.dev/v1alpha1\nkind: Project\napprovers: [tym83]\n",
		"bad rule id":      "apiVersion: agent-proof.dev/v1alpha1\nkind: Project\ndisable: [{rule: TEST-1, owner: a, until: \"2099-01-01\", reason: r}]\n",
	} {
		if _, err := policy.Parse([]byte(doc)); err == nil {
			t.Errorf("%s: Parse accepted %q", name, doc)
		}
	}
}

func TestBuiltinGateFilesCannotBeRemoved(t *testing.T) {
	t.Parallel()
	cfg, err := policy.Parse([]byte("apiVersion: agent-proof.dev/v1alpha1\nkind: Project\ngateFiles: [\"deploy/**\"]\n"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := policy.New(cfg, policy.Source{Rev: "base"})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{".agent-proof.yaml", ".github/workflows/x.yml", "Makefile", "deploy/x.yaml", "internal/testutil/x.go"} {
		if _, ok := p.GateFile(path); !ok {
			t.Errorf("%s is not a gate file", path)
		}
	}
	if _, ok := p.GateFile("pkg/a.go"); ok {
		t.Error("pkg/a.go is a gate file")
	}
}

func TestDisabledExpires(t *testing.T) {
	t.Parallel()
	cfg, err := policy.Parse([]byte("apiVersion: agent-proof.dev/v1alpha1\nkind: Project\ndisable: [{rule: AP-SIZE-001, owner: o, until: \"2026-06-01\", reason: migration}]\n"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := policy.New(cfg, policy.Source{Rev: "base"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := p.Disabled("AP-SIZE-001", time.Date(2026, 5, 31, 12, 0, 0, 0, time.UTC)); !ok {
		t.Error("rule not disabled before its date")
	}
	if _, ok := p.Disabled("AP-SIZE-001", time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)); ok {
		t.Error("rule still disabled after its date")
	}
}

func TestWeakenings(t *testing.T) {
	t.Parallel()
	base := policy.Config{Approvers: []int64{1}, Languages: []string{"go", "shell"}, GateFiles: []string{"deploy/**"}, Verify: policy.Verify{Command: "make test"}}
	head := policy.Config{
		Approvers: []int64{1, 2}, Languages: []string{"go"}, Exclude: []string{"pkg/**"},
		Verify: policy.Verify{Command: "true"}, Limits: policy.Limits{PRChangedLines: 5000},
		Disable: []policy.Disable{{Rule: "AP-TEST-002", Owner: "a", Until: "2099-01-01", Reason: "r"}},
	}
	var keys []string
	for _, w := range policy.Weakenings(base, head) {
		keys = append(keys, w.Key)
	}
	want := []string{"disable", "exclude", "gateFiles", "limits.prChangedLines", "approvers", "verify.command", "languages"}
	if diff := cmp.Diff(want, keys); diff != "" {
		t.Errorf("weakenings (-want +got):\n%s", diff)
	}
	tighter := base
	tighter.Limits.PRChangedLines = 100
	tighter.GateFiles = append(tighter.GateFiles, "charts/**")
	if w := policy.Weakenings(base, tighter); len(w) != 0 {
		t.Errorf("tightening reported as weakening: %+v", w)
	}
}

func TestEnforcement(t *testing.T) {
	t.Parallel()
	const header = "apiVersion: agent-proof.dev/v1alpha1\nkind: Project\n"
	for doc, want := range map[string]string{
		header:                             policy.Strict,
		header + "enforcement: strict\n":   policy.Strict,
		header + "enforcement: advisory\n": policy.Advisory,
	} {
		cfg, err := policy.Parse([]byte(doc))
		if err != nil {
			t.Fatalf("Parse(%q): %v", doc, err)
		}
		p, err := policy.New(cfg, policy.Source{Rev: "base"})
		if err != nil {
			t.Fatal(err)
		}
		if got := p.Enforcement(); got != want {
			t.Errorf("Parse(%q): enforcement %q, want %q", doc, got, want)
		}
		if p.Advisory() != (want == policy.Advisory) {
			t.Errorf("Parse(%q): Advisory() = %v", doc, p.Advisory())
		}
	}
	for _, bad := range []string{"warn", "Advisory", "off", ""} {
		doc := header + "enforcement: \"" + bad + "\"\n"
		if _, err := policy.Parse([]byte(doc)); err == nil {
			t.Errorf("Parse accepted enforcement %q", bad)
		}
	}
}

func TestBuiltinPolicyIsStrict(t *testing.T) {
	t.Parallel()
	p, err := policy.Load(func(string) ([]byte, bool, error) { return nil, false, nil }, "base")
	if err != nil {
		t.Fatal(err)
	}
	if p.Advisory() || p.Enforcement() != policy.Strict {
		t.Errorf("policy without a file is %q, want strict", p.Enforcement())
	}
}

func TestEnforcementChangeIsReportedBothWays(t *testing.T) {
	t.Parallel()
	strict := policy.Config{Approvers: []int64{1}}
	explicit := policy.Config{Approvers: []int64{1}, Enforcement: policy.Strict}
	advisory := policy.Config{Approvers: []int64{1}, Enforcement: policy.Advisory}
	for name, tc := range map[string]struct {
		base, head policy.Config
		want       string
	}{
		"strict to advisory":          {strict, advisory, "enforcement changed from strict to advisory"},
		"advisory to strict":          {advisory, strict, "enforcement changed from advisory to strict"},
		"advisory to explicit strict": {advisory, explicit, "enforcement changed from advisory to strict"},
	} {
		w := policy.Weakenings(tc.base, tc.head)
		if len(w) != 1 || w[0].Key != "enforcement" || w[0].Message != tc.want {
			t.Errorf("%s: weakenings %+v, want one enforcement change %q", name, w, tc.want)
		}
	}
	if w := policy.Weakenings(strict, explicit); len(w) != 0 {
		t.Errorf("default strict to explicit strict reported: %+v", w)
	}
}
