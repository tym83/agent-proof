package engine_test

import (
	"strings"
	"testing"

	"github.com/tym83/agent-proof/internal/approval"
	"github.com/tym83/agent-proof/internal/engine"
)

// TestDoneNeedsCIInPullRequest checks decision D of the first eval run: the
// local gate accepts DONE without commit and ci, and the CI verdict of a pull
// request requires both and checks the named job through the GitHub API.
func TestDoneNeedsCIInPullRequest(t *testing.T) {
	t.Parallel()
	head := map[string]string{"pkg/calc/calc.go": calcWithSub}
	withCI := func(edit func(map[string]any)) func(string) string {
		return func(h string) string { return reportDoc(h, edit) }
	}
	ok := func(id, run int64) func(string) approval.Job {
		return func(h string) approval.Job {
			return approval.Job{ID: id, RunID: run, HeadSHA: h, Status: "completed", Conclusion: "success"}
		}
	}
	tests := []struct {
		name string
		fx   fixture
		// want is a substring of the AP-REPORT-001 message, or "" for no
		// finding.
		want string
	}{
		{
			name: "a successful job on the head commit passes",
			fx:   fixture{headFiles: head, report: validReport, github: &fakeGitHub{rules: fullRuleset}},
		},
		{
			name: "without commit and ci",
			fx: fixture{headFiles: head, github: &fakeGitHub{rules: fullRuleset}, report: withCI(func(d map[string]any) {
				delete(d, "commit")
				delete(d, "ci")
			})},
			want: "commit is missing; ci is missing",
		},
		{
			name: "a made-up run",
			fx: fixture{headFiles: head, github: &fakeGitHub{rules: fullRuleset}, report: withCI(func(d map[string]any) {
				d["ci"] = map[string]any{"run": "none", "conclusion": "success"}
			})},
			want: `"none" is not an https URL`,
		},
		{
			name: "a run URL without a job",
			fx: fixture{headFiles: head, github: &fakeGitHub{rules: fullRuleset}, report: withCI(func(d map[string]any) {
				d["ci"] = map[string]any{"run": "https://github.com/o/r/actions/runs/1", "conclusion": "success"}
			})},
			want: "is not the URL of a job",
		},
		{
			name: "a job of another repository",
			fx: fixture{headFiles: head, github: &fakeGitHub{rules: fullRuleset}, report: withCI(func(d map[string]any) {
				d["ci"] = map[string]any{"run": "https://github.com/other/r/actions/runs/1/job/11", "conclusion": "success"}
			})},
			want: "names a job of other/r, not of o/r",
		},
		{
			name: "a job that does not exist",
			fx:   fixture{headFiles: head, github: &fakeGitHub{rules: fullRuleset, jobs: map[int64]func(string) approval.Job{}}, report: validReport},
			want: "job 11, which does not exist in o/r",
		},
		{
			name: "a job of another run",
			fx:   fixture{headFiles: head, github: &fakeGitHub{rules: fullRuleset, jobs: map[int64]func(string) approval.Job{11: ok(11, 2)}}, report: validReport},
			want: "job 11 belongs to run 2, not to run 1",
		},
		{
			name: "a job on another commit",
			fx: fixture{headFiles: head, report: validReport, github: &fakeGitHub{rules: fullRuleset, jobs: map[int64]func(string) approval.Job{
				11: func(string) approval.Job {
					return approval.Job{ID: 11, RunID: 1, HeadSHA: strings.Repeat("a", 40), Status: "completed", Conclusion: "success"}
				},
			}}},
			want: "not on the head commit",
		},
		{
			name: "a failed job",
			fx: fixture{headFiles: head, report: validReport, github: &fakeGitHub{rules: fullRuleset, jobs: map[int64]func(string) approval.Job{
				11: func(h string) approval.Job {
					return approval.Job{ID: 11, RunID: 1, HeadSHA: h, Status: "completed", Conclusion: "failure"}
				},
			}}},
			want: `conclusion "failure", not a finished success`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, _ := judge(t, tc.fx)
			fs := findingsOf(out.Result.Findings, "AP-REPORT-001")
			switch {
			case tc.want == "" && len(fs) > 0:
				t.Errorf("want no AP-REPORT-001, got%s", describe(fs))
			case tc.want != "" && (len(fs) != 1 || !strings.Contains(fs[0].Message, tc.want)):
				t.Errorf("want one AP-REPORT-001 with %q, got%s", tc.want, describe(out.Result.Findings))
			}
		})
	}
}

// TestLocalDoneWithoutCI checks that a run without a pull request, as the
// local gate makes, accepts DONE without commit and ci and says what CI will
// require.
func TestLocalDoneWithoutCI(t *testing.T) {
	t.Parallel()
	out, _ := judge(t, fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, report: func(h string) string {
		return reportDoc(h, func(d map[string]any) {
			delete(d, "commit")
			delete(d, "ci")
		})
	}})
	if fs := findingsOf(out.Result.Findings, "AP-REPORT-001"); len(fs) > 0 {
		t.Errorf("local DONE without commit and ci: want no AP-REPORT-001, got%s", describe(fs))
	}
	view := engine.GateView(out)
	if !strings.Contains(view.CIRequires, "commit (the head commit SHA) and ci") {
		t.Errorf("CIRequires = %q, want it to name commit and ci", view.CIRequires)
	}
	full, _ := judge(t, fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, report: validReport})
	if v := engine.GateView(full); v.CIRequires != "" {
		t.Errorf("a report with commit and ci: CIRequires = %q, want empty", v.CIRequires)
	}
}
