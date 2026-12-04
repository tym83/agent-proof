package actions_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/tym83/agent-proof/internal/lang/actions"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()
	src := []byte(`on: [pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    continue-on-error: true
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@0aaccfd150d50ccaeb58ebd88d36e91967a5f35b
      - uses: ./.github/actions/local
      - uses: docker://alpine@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
      - run: go test ./... || true
      - run: echo hello || true
      - run: git commit --no-verify -m x
`)
	items, err := actions.Analyze(src)
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, it := range items {
		kinds = append(kinds, it.Kind)
	}
	want := []string{actions.KindContinueOnError, actions.KindUnpinned, actions.KindOrTrue, actions.KindNoVerify}
	if d := cmp.Diff(want, kinds); d != "" {
		t.Errorf("items (-want +got):\n%s\n%+v", d, items)
	}
	for p, want := range map[string]bool{".github/workflows/ci.yml": true, ".github/workflows/a.yaml": true, "action.yml": true, "docs/ci.yml": false} {
		if actions.IsWorkflow(p) != want {
			t.Errorf("IsWorkflow(%s) = %v", p, !want)
		}
	}
}

// TestAnalyzeLinesPerJob checks that an action used in two jobs is located
// in each job, not twice at its first use; job names sort differently from
// their order in the file.
func TestAnalyzeLinesPerJob(t *testing.T) {
	t.Parallel()
	src := []byte(`on: [pull_request]
jobs:
  test:
    steps:
      - uses: actions/checkout@v4
      - uses: actions/checkout@v4
  e2e:
    steps:
      - uses: actions/checkout@v4
`)
	items, err := actions.Analyze(src)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, it := range items {
		got[it.Where] = it.Line
	}
	want := map[string]int{"jobs.test.steps[0]": 5, "jobs.test.steps[1]": 6, "jobs.e2e.steps[0]": 9}
	if d := cmp.Diff(want, got); d != "" {
		t.Errorf("lines (-want +got):\n%s", d)
	}
}
