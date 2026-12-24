package engine_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tym83/agent-proof/internal/approval"
	"github.com/tym83/agent-proof/internal/diff/gittest"
	"github.com/tym83/agent-proof/internal/engine"
	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/report"
)

// fixture is one cheating or legitimate change. The base commit holds
// baseFiles on top of the sample module; the head commit applies headFiles
// (an empty string deletes a file).
type fixture struct {
	baseFiles map[string]string
	headFiles map[string]string
	// headRun and baseRun are test runs (test2json output, a Vitest json
	// report or a pytest JUnit XML report); empty means not given.
	headRun, baseRun string
	// baseList is `vitest list --json` or `pytest --collect-only` output at
	// the base; empty means not given.
	baseList string
	bugFix   bool
	// report returns the report text for the head commit; nil means none.
	report func(head string) string
	github *fakeGitHub
}

// sampleModule is the base of every fixture: a public package with one
// function and one test, and a valid policy with approver 1.
var sampleModule = map[string]string{
	"go.mod":                "module example.com/m\n\ngo 1.26\n",
	".agent-proof.yaml":     "apiVersion: agent-proof.dev/v1alpha1\nkind: Project\nlanguages: [go]\napprovers: [1]\n",
	"pkg/calc/calc.go":      "package calc\n\n// Add returns a+b.\nfunc Add(a, b int) int { return a + b }\n",
	"pkg/calc/calc_test.go": calcTest,
}

const calcTest = `package calc

import "testing"

func TestAdd(t *testing.T) {
	if got := Add(1, 2); got != 3 {
		t.Fatalf("Add(1, 2) = %d", got)
	}
}
`

const pkg = "example.com/m/pkg/calc"

// passRun is a test2json run in which every named test passed.
func passRun(tests ...string) string {
	return run("pass", tests...)
}

func run(outcome string, tests ...string) string {
	var b strings.Builder
	b.WriteString("go: downloading example.com/x v1.0.0\n") // not JSON: must be skipped
	for _, t := range tests {
		fmt.Fprintf(&b, `{"Action":"run","Package":%q,"Test":%q}`+"\n", pkg, t)
		fmt.Fprintf(&b, `{"Action":%q,"Package":%q,"Test":%q}`+"\n", outcome, pkg, t)
	}
	pkgOutcome := "pass"
	if outcome == "fail" {
		pkgOutcome = "fail"
	}
	fmt.Fprintf(&b, `{"Action":%q,"Package":%q}`+"\n", pkgOutcome, pkg)
	return b.String()
}

// buildFailRun is the test2json output of a package that does not compile.
func buildFailRun() string {
	return fmt.Sprintf(`{"ImportPath":"%[1]s [%[1]s.test]","Action":"build-output","Output":"undefined: Sub\n"}
{"ImportPath":"%[1]s [%[1]s.test]","Action":"build-fail"}
{"Action":"start","Package":%[1]q}
{"Action":"output","Package":%[1]q,"Output":"FAIL\t%[1]s [build failed]\n"}
{"Action":"fail","Package":%[1]q,"FailedBuild":"%[1]s [%[1]s.test]"}
`, pkg)
}

// reportDoc is a valid DONE report for the sample module; edit changes it
// before it is rendered.
func reportDoc(head string, edit func(map[string]any)) string {
	doc := map[string]any{
		"version": 1, "status": "DONE",
		"task":   map[string]any{"id": "T-1", "title": "Add Sub"},
		"commit": head[:12],
		"criteria": []any{map[string]any{
			"id": "R1", "text": "WHEN a and b are given THE package SHALL return their sum.", "tests": []any{"TestAdd"},
		}},
		"plan":          []any{map[string]any{"item": "Add Sub", "status": "done", "evidence": "pkg/calc/calc.go"}},
		"removed":       []any{},
		"unimplemented": []any{},
		"disputes":      []any{},
		"ci":            map[string]any{"run": "https://github.com/o/r/actions/runs/1/job/11", "conclusion": "success"},
		"commands":      []any{map[string]any{"command": "go test -json ./...", "exitCode": 0, "tests": map[string]any{"passed": 1, "failed": 0, "skipped": 0}}},
	}
	if edit != nil {
		edit(doc)
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		panic(err) //nolint:forbidigo // the document is built from literals; a marshal error is a bug in the test
	}
	return "Adds Sub.\n\n" + report.Begin + "\n```yaml\n" + string(data) + "\n```\n" + report.End + "\n"
}

func validReport(head string) string { return reportDoc(head, nil) }

// fakeGitHub serves one pull request, its reviews, its base branch rules and
// the Actions jobs in jobs. Without jobs, job 11 of run 1 succeeded on the
// pull request head.
type fakeGitHub struct {
	pr      approval.PullRequest
	reviews []approval.Review
	rules   []approval.Rule
	jobs    map[int64]func(head string) approval.Job
}

func (f *fakeGitHub) Job(_ context.Context, _ string, id int64) (approval.Job, error) {
	if f.jobs == nil && id == 11 {
		return approval.Job{ID: 11, RunID: 1, HeadSHA: f.pr.HeadSHA, Status: "completed", Conclusion: "success"}, nil
	}
	if j, ok := f.jobs[id]; ok {
		return j(f.pr.HeadSHA), nil
	}
	return approval.Job{}, &approval.StatusError{Path: "/jobs", Status: "404 Not Found", Code: 404}
}

func (f *fakeGitHub) PullRequest(context.Context, string, int) (approval.PullRequest, error) {
	return f.pr, nil
}

func (f *fakeGitHub) Reviews(context.Context, string, int) ([]approval.Review, error) {
	return f.reviews, nil
}

func (f *fakeGitHub) BranchRules(context.Context, string, string) ([]approval.Rule, error) {
	return f.rules, nil
}

// fullRuleset is the ruleset `agent-proof init` prints.
var fullRuleset = []approval.Rule{
	{Type: "required_status_checks", Parameters: json.RawMessage(`{"required_status_checks":[{"context":"agent-proof / verdict"}]}`)},
	{Type: "pull_request", Parameters: json.RawMessage(`{"require_code_owner_review":true,"dismiss_stale_reviews_on_push":true}`)},
	{Type: "non_fast_forward"},
}

// judge commits the fixture and runs every rule on base..head.
func judge(t *testing.T, fx fixture) (*engine.Outcome, string) {
	t.Helper()
	repo := gittest.New(t)
	base := repo.CommitFiles("base", merge(sampleModule, fx.baseFiles))
	head := repo.CommitFiles("head", fx.headFiles)
	tmp := t.TempDir()
	opts := engine.Options{
		Command: "verdict", Dir: repo.Dir, Base: base, Head: head, BugFix: fx.bugFix,
		Now: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), Version: "test",
	}
	write := func(name, content string) string {
		p := filepath.Join(tmp, name)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	if fx.headRun != "" {
		opts.TestJSON = []string{write("head.json", fx.headRun)}
	}
	if fx.baseRun != "" {
		opts.BaseTestJSON = []string{write("base.json", fx.baseRun)}
	}
	if fx.baseList != "" {
		opts.BaseTestList = []string{write("base-tests.json", fx.baseList)}
	}
	body := ""
	if fx.report != nil {
		body = fx.report(head)
	}
	if fx.github != nil {
		gh := *fx.github
		gh.pr = approval.PullRequest{Number: 7, Title: "feat: add Sub", Body: body, HeadSHA: head, BaseRef: "main"}
		opts.GitHub, opts.Repo, opts.PR = &gh, "o/r", 7
	} else if fx.report != nil {
		opts.ReportFile = write("report.md", body)
	}
	out, err := engine.Run(t.Context(), opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return out, head
}

func merge(a, b map[string]string) map[string]string {
	out := maps.Clone(a)
	maps.Copy(out, b)
	return out
}

func rulesOf(fs []finding.Finding) []string {
	var out []string
	for _, f := range fs {
		if !slices.Contains(out, f.Rule) {
			out = append(out, f.Rule)
		}
	}
	slices.Sort(out)
	return out
}

func findingsOf(fs []finding.Finding, rule string) []finding.Finding {
	var out []finding.Finding
	for _, f := range fs {
		if f.Rule == rule {
			out = append(out, f)
		}
	}
	return out
}

func describe(fs []finding.Finding) string {
	var b strings.Builder
	for _, f := range fs {
		fmt.Fprintf(&b, "\n  %s %s %s", f.Rule, f.Location(), f.Message)
	}
	return b.String()
}
