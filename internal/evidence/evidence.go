// Package evidence builds evidence.json, the record of what the verdict job
// measured, compares the acceptance report's claims with it and renders the
// job summary that puts claims next to measurements.
package evidence

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/lang/golang"
	"github.com/tym83/agent-proof/internal/policy"
	"github.com/tym83/agent-proof/internal/report"
	"github.com/tym83/agent-proof/internal/schema"
)

// SchemaVersion identifies the evidence format, schemas/evidence.v1.json.
const SchemaVersion = "agent-proof.dev/evidence/v1"

// Evidence is evidence.json.
type Evidence struct {
	SchemaVersion string            `json:"schemaVersion"`
	Tool          Tool              `json:"tool"`
	Repository    string            `json:"repository,omitempty"`
	PullRequest   int               `json:"pullRequest,omitempty"`
	Base          string            `json:"base"`
	Head          string            `json:"head"`
	Policy        policy.Source     `json:"policy"`
	Rules         Rules             `json:"rules"`
	Tests         *Tests            `json:"tests,omitempty"`
	BaseRun       *Tests            `json:"baseRun,omitempty"`
	Coverage      *Coverage         `json:"coverage,omitempty"`
	Report        ReportState       `json:"report"`
	Findings      []finding.Finding `json:"findings"`
	Counts        finding.Counts    `json:"counts"`
	// Verdict is "pass" when no finding blocks, otherwise "fail".
	Verdict string `json:"verdict"`
	// Enforcement is the mode of the base policy: strict or advisory.
	Enforcement string `json:"enforcement,omitempty"`
	// Notes are diagnostics: unparsable files, stale approvals.
	Notes []string `json:"notes,omitempty"`
}

// Tool is the CLI that produced the evidence.
type Tool struct {
	Version string `json:"version"`
	Commit  string `json:"commit,omitempty"`
}

// Rules says which rules ran.
type Rules struct {
	Enabled      []string       `json:"enabled"`
	Disabled     []Disabled     `json:"disabled,omitempty"`
	NotEvaluated []NotEvaluated `json:"notEvaluated,omitempty"`
}

// Disabled is a rule switched off by the base policy.
type Disabled struct {
	Rule   string `json:"rule"`
	Owner  string `json:"owner"`
	Until  string `json:"until"`
	Reason string `json:"reason"`
}

// NotEvaluated is a rule that lacked input in this run.
type NotEvaluated struct {
	Rule   string `json:"rule"`
	Reason string `json:"reason"`
}

// Tests summarises one go test -json run.
type Tests struct {
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
	// IgnoredLines counts input lines that were not test2json events.
	IgnoredLines int                 `json:"ignoredLines,omitempty"`
	Failures     []golang.TestResult `json:"failures,omitempty"`
}

// Coverage is diff coverage: the share of added, instrumented Go lines that
// the tests executed.
type Coverage struct {
	Instrumented int     `json:"instrumented"`
	Covered      int     `json:"covered"`
	Percent      float64 `json:"percent"`
}

// ReportState records the report the verdict judged.
type ReportState struct {
	Present bool   `json:"present"`
	Valid   bool   `json:"valid"`
	Status  string `json:"status,omitempty"`
	// BodySHA256 is the hash of the text the report was read from, so a
	// later edit is visible.
	BodySHA256 string `json:"bodySha256,omitempty"`
}

// SummarizeRun counts a test run.
func SummarizeRun(run *golang.TestRun) Tests {
	p, f, s := run.Counts()
	return Tests{Passed: p, Failed: f, Skipped: s, IgnoredLines: run.Ignored, Failures: run.Failures()}
}

// Write validates the evidence against its schema and writes it to path.
func Write(path string, ev Evidence) error {
	data, err := json.MarshalIndent(ev, "", "  ")
	if err != nil {
		return fmt.Errorf("encode evidence: %w", err)
	}
	if err := schema.ValidateJSON(schema.Evidence, data); err != nil {
		return fmt.Errorf("evidence does not match its schema: %w", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil { //nolint:gosec // G306: evidence.json is a CI artefact meant to be read by others
		return fmt.Errorf("write evidence: %w", err)
	}
	return nil
}

// Mismatch is one claim of the report that differs from the measurement.
type Mismatch struct {
	Field    string
	Claimed  string
	Measured string
}

// CompareReport returns the report's claims that contradict the evidence:
// the head commit, and the exit code and test totals of every command that
// runs the whole Go test suite, which is what the verdict job measures.
// Commands that run a subset or another tool cannot be compared and are
// left alone.
func CompareReport(r *report.Report, measured *Tests, headCommit string) []Mismatch {
	var out []Mismatch
	if r.Commit != "" && headCommit != "" && !strings.HasPrefix(headCommit, r.Commit) {
		out = append(out, Mismatch{Field: "commit", Claimed: r.Commit, Measured: headCommit})
	}
	if measured == nil {
		return out
	}
	for i, c := range r.Commands {
		if !wholeGoSuite(c.Command) {
			continue
		}
		field := fmt.Sprintf("commands[%d] (%s)", i, c.Command)
		if c.ExitCode == 0 && measured.Failed > 0 {
			out = append(out, Mismatch{Field: field + " exitCode", Claimed: "0", Measured: strconv.Itoa(measured.Failed) + " failed tests"})
		}
		if c.Tests == nil {
			continue
		}
		for _, pair := range []struct {
			name      string
			got, want int
		}{
			{"passed", c.Tests.Passed, measured.Passed},
			{"failed", c.Tests.Failed, measured.Failed},
			{"skipped", c.Tests.Skipped, measured.Skipped},
		} {
			if pair.got != pair.want {
				out = append(out, Mismatch{Field: field + " tests." + pair.name, Claimed: strconv.Itoa(pair.got), Measured: strconv.Itoa(pair.want)})
			}
		}
	}
	return out
}

func wholeGoSuite(cmd string) bool {
	runsGo := strings.Contains(cmd, "go test") || strings.Contains(cmd, "gotestsum")
	return runsGo && strings.Contains(cmd, "./...") && !strings.Contains(cmd, "-run") && !strings.Contains(cmd, "-short")
}
