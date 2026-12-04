package engine_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tym83/agent-proof/internal/diff/gittest"
	"github.com/tym83/agent-proof/internal/engine"
)

// TestNoReportSkipsReportRulesOnly checks the history mode: the report rules
// are listed as not evaluated with the pilot reason, the code rules still run,
// and the reproduce line names the mode.
func TestNoReportSkipsReportRulesOnly(t *testing.T) {
	t.Parallel()
	repo := gittest.New(t)
	base := repo.CommitFiles("base", sampleModule)
	head := repo.CommitFiles("head", map[string]string{"pkg/calc/calc_test.go": ""})
	out, err := engine.Run(t.Context(), engine.Options{
		Command: "verdict", Dir: repo.Dir, Base: base, Head: head, NoReport: true, LocalReport: false,
		Now: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), Version: "test",
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	for _, f := range out.Result.Findings {
		if strings.HasPrefix(f.Rule, "AP-REPORT-") {
			t.Errorf("report rule ran with NoReport: %s %s", f.Rule, f.Message)
		}
	}
	if len(findingsOf(out.Result.Findings, "AP-TEST-001")) == 0 {
		t.Errorf("AP-TEST-001 missing; code rules must still run:%s", describe(out.Result.Findings))
	}
	skipped := map[string]bool{}
	for _, n := range out.Evidence.Rules.NotEvaluated {
		if n.Reason == engine.NoReportReason {
			skipped[n.Rule] = true
		}
	}
	for _, rule := range []string{"AP-REPORT-001", "AP-REPORT-002", "AP-REPORT-003"} {
		if !skipped[rule] {
			t.Errorf("%s is not listed as skipped by --no-report in the evidence: %+v", rule, out.Evidence.Rules.NotEvaluated)
		}
	}
	for _, rule := range out.Evidence.Rules.Enabled {
		if strings.HasPrefix(rule, "AP-REPORT-") {
			t.Errorf("%s listed as enabled with NoReport", rule)
		}
	}
	if !strings.HasSuffix(out.Result.Reproduce, " --no-report") {
		t.Errorf("reproduce line %q does not name --no-report", out.Result.Reproduce)
	}
	if out.Evidence.Report.Present {
		t.Error("evidence says a report was present, but NoReport reads none")
	}
}

// TestNoReportRefusesGateInputs checks that the history mode cannot be
// combined with the inputs of a gate run: a pull request or a report file.
func TestNoReportRefusesGateInputs(t *testing.T) {
	t.Parallel()
	repo := gittest.New(t)
	base := repo.CommitFiles("base", sampleModule)
	for name, opts := range map[string]engine.Options{
		"pr":     {PR: 7, Repo: "o/r", GitHub: &fakeGitHub{}},
		"report": {ReportFile: "report.md"},
	} {
		opts.Command, opts.Dir, opts.Base, opts.Head, opts.NoReport = "verdict", repo.Dir, base, base, true
		_, err := engine.Run(t.Context(), opts)
		var usage *engine.UsageError
		if !errors.As(err, &usage) || !strings.Contains(err.Error(), "--no-report") {
			t.Errorf("%s: NoReport with a gate input: err %v, want a usage error naming --no-report", name, err)
		}
	}
}
