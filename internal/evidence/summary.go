package evidence

import (
	"fmt"
	"strings"

	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/policy"
	"github.com/tym83/agent-proof/internal/report"
)

// Summary renders the GitHub job summary: the report's claims next to what
// CI measured, then the findings and the rules that did not run.
func Summary(ev Evidence, r *report.Report) string {
	var b strings.Builder
	verdict := "passed"
	if ev.Verdict != "pass" {
		verdict = "failed"
	}
	if ev.Enforcement == policy.Advisory {
		b.WriteString(finding.AdvisoryLine + "\n\n")
		if ev.Verdict != "pass" {
			verdict = "found blocking findings (advisory)"
		}
	}
	fmt.Fprintf(&b, "## agent-proof verdict %s\n\n", verdict)
	fmt.Fprintf(&b, "agent-proof %s judged %s against base %s with the %s policy.\n\n", ev.Tool.Version, short(ev.Head), short(ev.Base), policyName(ev))

	claims(&b, ev, r)
	findings(&b, ev)
	return b.String()
}

// claims writes the table of what the report claims next to what CI measured.
func claims(b *strings.Builder, ev Evidence, r *report.Report) {
	b.WriteString("| | Report claims | CI measured |\n|---|---|---|\n")
	status := "no valid report"
	if r != nil {
		status = string(r.Status)
	}
	fmt.Fprintf(b, "| Status | %s | %s |\n", status, ev.Verdict)
	if r != nil && r.Commit != "" {
		fmt.Fprintf(b, "| Commit | %s | %s |\n", r.Commit, short(ev.Head))
	}
	claimed := claimedTests(r)
	measured := "not measured"
	if ev.Tests != nil {
		measured = fmt.Sprintf("%d passed, %d failed, %d skipped", ev.Tests.Passed, ev.Tests.Failed, ev.Tests.Skipped)
	}
	fmt.Fprintf(b, "| Tests | %s | %s |\n", claimed, measured)
	if ev.Coverage != nil {
		fmt.Fprintf(b, "| Diff coverage | | %.1f%% of %d changed lines |\n", ev.Coverage.Percent, ev.Coverage.Instrumented)
	}
	if r != nil {
		fmt.Fprintf(b, "| Criteria | %d | |\n", len(r.Criteria))
		if len(r.NeedsApproval) > 0 {
			fmt.Fprintf(b, "| Needs approval | %s | |\n", strings.Join(r.ApprovalIDs(), " "))
		}
	}
}

func claimedTests(r *report.Report) string {
	if r == nil {
		return "not reported"
	}
	for _, c := range r.Commands {
		if c.Tests != nil && wholeGoSuite(c.Command) {
			return fmt.Sprintf("%d passed, %d failed, %d skipped", c.Tests.Passed, c.Tests.Failed, c.Tests.Skipped)
		}
	}
	return "not reported"
}

// findings writes the findings, the rules that did not run and the disabled
// rules.
func findings(b *strings.Builder, ev Evidence) {
	c := ev.Counts
	fmt.Fprintf(b, "\n### Findings: %d, %d approved, %d blocking, %d warnings\n\n", c.Errors, c.Approved, c.Blocking, c.Warnings)
	if len(ev.Findings) > 0 {
		b.WriteString("| Rule | Where | Finding | ID |\n|---|---|---|---|\n")
		for _, f := range ev.Findings {
			state := ""
			if f.Approval != nil {
				state = " (approved)"
			}
			fmt.Fprintf(b, "| %s | %s | %s%s | `%s` |\n", f.Rule, cell(f.Location()), cell(f.Message), state, f.ID)
		}
	}
	if len(ev.Rules.NotEvaluated) > 0 {
		b.WriteString("\nNot evaluated in this run:\n\n")
		for _, n := range ev.Rules.NotEvaluated {
			fmt.Fprintf(b, "- %s: %s\n", n.Rule, n.Reason)
		}
	}
	for _, d := range ev.Rules.Disabled {
		fmt.Fprintf(b, "\n%s is disabled until %s by %s: %s\n", d.Rule, d.Until, d.Owner, d.Reason)
	}
}

func policyName(ev Evidence) string {
	if ev.Policy.Builtin {
		return "built-in"
	}
	return "base"
}

func cell(s string) string {
	return strings.NewReplacer("|", `\|`, "\n", " ").Replace(s)
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}
