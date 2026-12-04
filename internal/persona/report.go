// Package persona checks persona walkthrough reports (principles U-15 and
// U-16): it validates each report against schemas/persona-report.v1.json,
// recomputes the verdict from the steps, verifies the evidence files, and
// groups findings across runs so that only reproduced findings count.
package persona

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Verdicts of a walkthrough.
const (
	Succeeded = "succeeded"
	GaveUp    = "gave_up"
	Blocked   = "blocked"
)

// Report is one walkthrough: one persona, one goal, one run.
type Report struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Persona    struct {
		ID                   string `json:"id"`
		IrritationThreshold  int    `json:"irritationThreshold"`
		AttentionBudgetSteps int    `json:"attentionBudgetSteps"`
	} `json:"persona"`
	RunID string `json:"runId"`
	URL   string `json:"url"`
	Site  struct {
		HeadSHA string `json:"headSha,omitempty"`
		Version string `json:"version,omitempty"`
	} `json:"site"`
	Engine struct {
		Tool  string `json:"tool"`
		Model string `json:"model,omitempty"`
	} `json:"engine"`
	StartedAt    string       `json:"startedAt,omitempty"`
	FinishedAt   string       `json:"finishedAt,omitempty"`
	Goal         string       `json:"goal"`
	SuccessCheck SuccessCheck `json:"successCheck"`
	Steps        []Step       `json:"steps"`
	Irritation   int          `json:"irritationCount"`
	Verdict      string       `json:"verdict"`
	StopReason   string       `json:"stopReason"`
	Findings     []Finding    `json:"findings"`
	NotChecked   []string     `json:"notChecked"`
}

// SuccessCheck is the scripted check of the goal.
type SuccessCheck struct {
	Description string `json:"description"`
	Kind        string `json:"kind"`
	Expected    string `json:"expected"`
	Result      string `json:"result"`
	Observed    string `json:"observed,omitempty"`
	MetAtStep   int    `json:"metAtStep,omitempty"`
}

// Step is one action of the persona and what it saw.
type Step struct {
	N               int    `json:"n"`
	Action          string `json:"action"`
	URL             string `json:"url,omitempty"`
	Observation     string `json:"observation"`
	Screenshot      string `json:"screenshot"`
	Confused        bool   `json:"confused"`
	ConfusionReason string `json:"confusionReason,omitempty"`
}

// Finding is a problem the persona met.
type Finding struct {
	Title        string     `json:"title"`
	Severity     string     `json:"severity"`
	Category     string     `json:"category"`
	URL          string     `json:"url"`
	Target       string     `json:"target"`
	Description  string     `json:"description"`
	Expected     string     `json:"expected"`
	Heuristic    string     `json:"heuristic,omitempty"`
	Evidence     []Evidence `json:"evidence"`
	Reproduction []string   `json:"reproduction,omitempty"`
}

// Evidence backs a finding: a screenshot, a step, or a failed site check.
type Evidence struct {
	Kind  string `json:"kind"`
	Path  string `json:"path,omitempty"`
	Step  int    `json:"step,omitempty"`
	Rule  string `json:"rule,omitempty"`
	Route string `json:"route,omitempty"`
}

func decodeStrict(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	return nil
}

// ComputeVerdict derives the verdict from the steps and the persona's
// limits, and returns the step after which the persona had to stop (0 when
// no limit was reached). The persona gives up at the step where the number
// of confusing moments reaches the irritation threshold, or at the last step
// of the attention budget; it succeeded only if the success check passed at
// or before that step.
func ComputeVerdict(r *Report) (verdict string, stopAt int) {
	confused := 0
	for _, s := range r.Steps {
		if s.Confused {
			confused++
			if confused >= r.Persona.IrritationThreshold && stopAt == 0 {
				stopAt = s.N
			}
		}
	}
	budget := r.Persona.AttentionBudgetSteps
	if len(r.Steps) >= budget && (stopAt == 0 || budget < stopAt) {
		stopAt = budget
	}
	met := r.SuccessCheck.Result == "pass" && r.SuccessCheck.MetAtStep > 0
	switch {
	case met && (stopAt == 0 || r.SuccessCheck.MetAtStep <= stopAt):
		return Succeeded, stopAt
	case stopAt > 0:
		return GaveUp, stopAt
	default:
		return Blocked, 0
	}
}
