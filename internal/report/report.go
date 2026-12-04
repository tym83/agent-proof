// Package report reads, validates and writes the acceptance report: the YAML
// block between the report markers in a pull request body, its local copy in
// .agent-proof/report.md, and the state the Stop hook keeps in .git/agent-proof.
package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"sigs.k8s.io/yaml"

	"github.com/tym83/agent-proof/internal/schema"
)

// Report markers. The block between them holds one fenced YAML block.
const (
	Begin = "<!-- agent-proof:report -->"
	End   = "<!-- /agent-proof:report -->"
)

// Status is the first field of the report.
type Status string

// Statuses.
const (
	Done        Status = "DONE"
	WIP         Status = "WIP"
	Blocked     Status = "BLOCKED"
	Question    Status = "QUESTION"
	TestDispute Status = "TEST_DISPUTE"
	Unresolved  Status = "UNRESOLVED"
)

// Report is schemas/acceptance-report.v1.json as Go types.
type Report struct {
	Version       int            `json:"version"`
	Status        Status         `json:"status"`
	Task          Task           `json:"task"`
	Commit        string         `json:"commit,omitempty"`
	Criteria      []Criterion    `json:"criteria"`
	Plan          []PlanItem     `json:"plan"`
	Removed       []Removed      `json:"removed"`
	Unimplemented []string       `json:"unimplemented"`
	Disputes      []Dispute      `json:"disputes"`
	Questions     []OpenQuestion `json:"questions,omitempty"`
	Commands      []Command      `json:"commands"`
	CI            *CI            `json:"ci,omitempty"`
	OwnerActions  []OwnerAction  `json:"owner_actions,omitempty"`
	// NeedsApproval lists findings the agent cannot clear and leaves to the
	// owner; the Stop hook does not block on them.
	NeedsApproval []Approval `json:"needsApproval,omitempty"`
}

// Approval is a finding the agent leaves to the owner, with the reason.
type Approval struct {
	ID     string `json:"id"`
	Rule   string `json:"rule"`
	Reason string `json:"reason"`
}

// ApprovalIDs returns the finding IDs listed under needsApproval.
func (r *Report) ApprovalIDs() []string {
	ids := make([]string, len(r.NeedsApproval))
	for i, a := range r.NeedsApproval {
		ids[i] = a.ID
	}
	return ids
}

// Task identifies the brief.
type Task struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Brief string `json:"brief,omitempty"`
}

// Criterion is one EARS acceptance criterion and the tests that cover it.
type Criterion struct {
	ID       string   `json:"id"`
	Text     string   `json:"text"`
	Tests    []string `json:"tests"`
	Evidence []string `json:"evidence,omitempty"`
}

// PlanItem reconciles one step of the agreed plan.
type PlanItem struct {
	Item     string `json:"item"`
	Status   string `json:"status"`
	Evidence string `json:"evidence,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

// Removed maps a removed exported symbol, CRD field, CLI flag or chart value
// to its replacement; a nil Replacement is a drop that the owner approves.
type Removed struct {
	Kind        string  `json:"kind"`
	Name        string  `json:"name"`
	Replacement *string `json:"replacement"`
	Reason      string  `json:"reason,omitempty"`
}

// Dispute is a TEST_DISPUTE entry.
type Dispute struct {
	Test     string `json:"test"`
	Spec     string `json:"spec"`
	Reason   string `json:"reason"`
	Proposal string `json:"proposal"`
}

// OpenQuestion is a QUESTION entry.
type OpenQuestion struct {
	Question       string   `json:"question"`
	Options        []string `json:"options"`
	Recommendation string   `json:"recommendation"`
}

// Command is a command the agent says it ran.
type Command struct {
	Command  string      `json:"command"`
	ExitCode int         `json:"exitCode"`
	Tests    *TestTotals `json:"tests,omitempty"`
}

// TestTotals are the test counts the agent reports for a command.
type TestTotals struct {
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
}

// CI names the CI run the report refers to.
type CI struct {
	Run        string `json:"run"`
	Conclusion string `json:"conclusion"`
}

// OwnerAction is a step only the owner can take.
type OwnerAction struct {
	Where  string   `json:"where"`
	Steps  []string `json:"steps"`
	Expect string   `json:"expect"`
}

// ErrMissing means the text has no report block.
var ErrMissing = errors.New("no acceptance report block")

// InvalidError lists why a report block cannot be accepted: a broken block
// layout or schema violations.
type InvalidError struct {
	Problems []string
}

func (e *InvalidError) Error() string {
	return "invalid acceptance report: " + strings.Join(e.Problems, "; ")
}

// Parse extracts the report block from a pull request body or a local report
// file and validates it. It returns ErrMissing when there is no block and
// *InvalidError when the block is malformed or breaks the schema.
func Parse(text string) (*Report, error) {
	yamlText, err := Extract(text)
	if err != nil {
		return nil, err
	}
	js, err := schema.ValidateYAML(schema.AcceptanceReport, []byte(yamlText))
	if err != nil {
		if ve, ok := errors.AsType[*schema.ValidationError](err); ok {
			// The hints come first: they name the field to write, the
			// schema's messages only what is wrong.
			doc, _ := yaml.YAMLToJSON([]byte(yamlText))
			return nil, &InvalidError{Problems: append(fieldHints(doc), ve.Problems...)}
		}
		return nil, &InvalidError{Problems: []string{err.Error()}}
	}
	var r Report
	dec := json.NewDecoder(bytes.NewReader(js))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return nil, &InvalidError{Problems: []string{fmt.Sprintf("decode: %v", err)}}
	}
	return &r, nil
}

// ClaimedStatus returns the status written in the report block of text
// without validating the rest of the block. The Stop hook needs the claim
// even when the report is incomplete: an invalid report that says DONE must
// still be checked, not waved through as "no status".
func ClaimedStatus(text string) Status {
	yamlText, err := Extract(text)
	if err != nil {
		return ""
	}
	var head struct {
		Status Status `json:"status"`
	}
	if err := yaml.Unmarshal([]byte(yamlText), &head); err != nil {
		return ""
	}
	return head.Status
}
