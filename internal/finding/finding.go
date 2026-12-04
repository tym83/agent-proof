// Package finding defines a finding, its stable ID, how owner approvals and
// dispute decisions clear findings, and the text, JSON and GitHub output
// formats.
package finding

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"
)

// Severity of a finding. Only errors fail a run; warnings are reported.
type Severity string

// Severities.
const (
	Error   Severity = "error"
	Warning Severity = "warning"
)

// Finding is one violation of one rule.
type Finding struct {
	// ID is stable across line shifts: a hash of the rule, the file, the
	// enclosing scope, the normalised code and an occurrence index.
	ID       string   `json:"id"`
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	// Scope is the enclosing function, test, make target or config key.
	Scope string `json:"scope,omitempty"`
	// Test names the test the finding is about, as it appears in the code
	// (TestName or TestName/subtest); dispute decisions match on it.
	Test    string `json:"test,omitempty"`
	Message string `json:"message"`
	// Was quotes the code that the change removed or replaced.
	Was string `json:"was,omitempty"`
	Fix string `json:"fix,omitempty"`
	// Approval is set when an approver cleared the finding.
	Approval *Approval `json:"approval,omitempty"`

	// Code is the normalised code the ID is computed from. It is not
	// printed: Was carries what a human needs.
	Code string `json:"-"`
}

// Approval records who cleared a finding and how.
type Approval struct {
	// By is the approver's numeric GitHub user ID.
	By    int64  `json:"by"`
	Login string `json:"login,omitempty"`
	// Via is "approve" for a review listing the finding ID, or "dispute"
	// for an accepted test dispute.
	Via string `json:"via"`
}

// Blocking reports whether the finding fails a run.
func (f Finding) Blocking() bool { return f.Severity == Error && f.Approval == nil }

// Location returns "file:line", "file" or "" for findings without a file.
func (f Finding) Location() string {
	switch {
	case f.File == "":
		return ""
	case f.Line > 0:
		return f.File + ":" + strconv.Itoa(f.Line)
	default:
		return f.File
	}
}

// Sort orders findings by file, line and rule.
func Sort(fs []Finding) {
	slices.SortStableFunc(fs, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line),
			cmp.Compare(a.Rule, b.Rule), cmp.Compare(a.Message, b.Message))
	})
}

// AssignIDs sorts findings and sets their IDs. Findings with the same rule,
// file, scope and code get consecutive occurrence indexes, so two identical
// removals in one file have different IDs and one approval clears only one.
func AssignIDs(fs []Finding) {
	Sort(fs)
	seen := map[string]int{}
	for i := range fs {
		f := &fs[i]
		code := f.Code
		if code == "" {
			code = f.Message
		}
		key := strings.Join([]string{f.Rule, f.File, f.Scope, normalise(code)}, "\x00")
		occurrence := seen[key]
		seen[key]++
		sum := sha256.Sum256([]byte(key + "\x00" + strconv.Itoa(occurrence)))
		f.ID = hex.EncodeToString(sum[:6])
	}
}

// normalise collapses whitespace, so reformatting does not change an ID.
func normalise(code string) string { return strings.Join(strings.Fields(code), " ") }

// Counts summarises a list of findings.
type Counts struct {
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
	Approved int `json:"approved"`
	Blocking int `json:"blocking"`
}

// Count returns the counts for fs.
func Count(fs []Finding) Counts {
	var c Counts
	for _, f := range fs {
		if f.Severity == Warning {
			c.Warnings++
			continue
		}
		c.Errors++
		if f.Approval != nil {
			c.Approved++
		} else {
			c.Blocking++
		}
	}
	return c
}
