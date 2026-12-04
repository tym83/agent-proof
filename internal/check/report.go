package check

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/tym83/agent-proof/internal/evidence"
	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/lang/golang"
	"github.com/tym83/agent-proof/internal/report"
)

const reportLocation = "pull request body"

// size is AP-SIZE-001: changed lines outside excluded paths over the limit.
func size(in *Input) ([]finding.Finding, error) {
	total, files := 0, 0
	for _, c := range in.Changes {
		if c.Binary || in.Policy.Excluded(c.Path) {
			continue
		}
		total += c.ChangedLines()
		files++
	}
	limit := in.Policy.PRChangedLines()
	if total <= limit {
		return nil, nil
	}
	f := newFinding("AP-SIZE-001", "", 0, "", strconv.Itoa(limit),
		fmt.Sprintf("%d changed lines in %d files, over the limit of %d", total, files, limit))
	f.Fix = "split the pull request; generated files belong under exclude in the base policy"
	return []finding.Finding{f}, nil
}

// reportValid is AP-REPORT-001: the report is missing, malformed, breaks the
// schema, or its status is not DONE.
func reportValid(in *Input) ([]finding.Finding, error) {
	if !in.ReportLoaded {
		return nil, skip("no report source (--pr, --report or a local report)")
	}
	fix := "fill the YAML block between the report markers; 'agent-proof report template' prints every field with a note, and the gate needs status DONE"
	var invalid *report.InvalidError
	var f finding.Finding
	switch {
	case errors.Is(in.ReportErr, report.ErrMissing):
		f = newFinding("AP-REPORT-001", "", 0, reportLocation, "missing", "acceptance report missing")
	case errors.As(in.ReportErr, &invalid):
		f = newFinding("AP-REPORT-001", "", 0, reportLocation, "invalid", "acceptance report invalid: "+strings.Join(invalid.Problems, "; "))
	case in.ReportErr != nil:
		return nil, in.ReportErr
	case in.Report.Status != report.Done:
		f = newFinding("AP-REPORT-001", "", 0, reportLocation, "status "+string(in.Report.Status),
			"acceptance report status is "+string(in.Report.Status)+", not DONE")
		fix = "finish the work and set status DONE, or wait for the owner to answer"
	case in.CIRequired && len(ciProblems(in)) > 0:
		f = newFinding("AP-REPORT-001", "", 0, reportLocation, "ci",
			"the DONE report is not backed by CI: "+strings.Join(ciProblems(in), "; "))
		fix = "set commit to the head commit SHA and ci.run to the URL of a job of this repository's CI that succeeded on that commit, then run agent-proof report push"
	default:
		return nil, nil
	}
	f.Fix = fix
	return []finding.Finding{f}, nil
}

// ciProblems lists what a DONE report lacks for the CI verdict: the head
// commit, the CI job, and what the engine found wrong with that job.
func ciProblems(in *Input) []string {
	var out []string
	if in.Report.Commit == "" {
		out = append(out, "commit is missing")
	}
	if in.Report.CI == nil {
		out = append(out, "ci is missing")
	}
	return append(out, in.CIProblems...)
}

// reportMatchesEvidence is AP-REPORT-002: claims in the report that differ
// from what the verdict job measured.
func reportMatchesEvidence(in *Input) ([]finding.Finding, error) {
	if in.Report == nil {
		return nil, skip("no valid report")
	}
	var measured *evidence.Tests
	if in.HeadRun != nil {
		t := evidence.SummarizeRun(in.HeadRun)
		measured = &t
	}
	var out []finding.Finding
	for _, m := range evidence.CompareReport(in.Report, measured, in.HeadCommit) {
		f := newFinding("AP-REPORT-002", "", 0, m.Field, m.Field+"\x00"+m.Claimed,
			fmt.Sprintf("report claims %s = %s, CI measured %s", m.Field, m.Claimed, m.Measured))
		f.Fix = "report commands, exit codes and test totals exactly as run on the head commit"
		out = append(out, f)
	}
	return out, nil
}

// criteriaMapped is AP-REPORT-003: a criterion without a test, or one mapped
// to a test that does not exist at head.
func criteriaMapped(in *Input) ([]finding.Finding, error) {
	if in.Report == nil {
		return nil, skip("no valid report")
	}
	names, err := headTestNames(in)
	if err != nil {
		return nil, err
	}
	var out []finding.Finding
	for _, c := range in.Report.Criteria {
		if len(c.Tests) == 0 {
			f := newFinding("AP-REPORT-003", "", 0, c.ID, c.ID, "criterion "+c.ID+" has no test")
			f.Fix = "name the test that verifies " + c.ID
			out = append(out, f)
			continue
		}
		for _, t := range c.Tests {
			ok, err := testExists(in, names, t)
			if err != nil {
				return nil, err
			}
			if ok {
				continue
			}
			f := newFinding("AP-REPORT-003", "", 0, c.ID, c.ID+"\x00"+t, "criterion "+c.ID+" maps to "+t+", which does not exist at head")
			f.Fix = "name a test that exists, as it appears in the code: TestName or TestName/subtest"
			out = append(out, f)
		}
	}
	return out, nil
}

// headTestNames returns every top-level test and literal subtest name at
// head; a test with dynamic subtest names is stored as "TestX/*".
func headTestNames(in *Input) (map[string]bool, error) {
	files, err := in.Head.TestFiles()
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, f := range files {
		for _, t := range f.Tests {
			names[t.Name] = true
			for _, s := range t.Subtests {
				names[s] = true
			}
			for _, a := range append(append([]golang.Site{}, t.Asserts...), t.Skips...) {
				if strings.Contains(a.Scope, "/*") {
					names[t.Name+"/*"] = true
				}
			}
		}
	}
	return names, nil
}

// testExists resolves a test reference from the report: a Go test name with
// an optional package prefix ("dir.TestX/sub"), or a file path for tests in
// other languages ("test/e2e/install.sh", "web/app.spec.ts: title").
func testExists(in *Input, names map[string]bool, ref string) (bool, error) {
	name := ref
	if i := strings.LastIndex(name, "."); i >= 0 && strings.HasPrefix(name[i+1:], "Test") && !strings.Contains(name[:i], "/Test") {
		name = name[i+1:]
	}
	if names[name] {
		return true, nil
	}
	if top, _, ok := strings.Cut(name, "/"); ok && names[top+"/*"] {
		return true, nil
	}
	if in.HeadRun != nil && in.HeadRun.ExecutedAnywhere(name) {
		return true, nil
	}
	file, _, _ := strings.Cut(ref, ":")
	file = strings.TrimSpace(file)
	if strings.Contains(file, "/") || strings.Contains(file, ".") {
		_, ok, err := in.Head.Read(file)
		return ok, err
	}
	return false, nil
}
