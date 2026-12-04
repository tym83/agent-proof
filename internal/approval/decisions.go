package approval

import (
	"regexp"
	"slices"
	"strings"

	"github.com/tym83/agent-proof/internal/finding"
)

var (
	approveLine = regexp.MustCompile(`(?m)^\s*agent-proof\s+approve\s+(.+?)\s*$`)
	disputeLine = regexp.MustCompile(`(?m)^\s*agent-proof\s+dispute\s+(\S+)\s+(accept|reject)\s*$`)
	findingID   = regexp.MustCompile(`^[0-9a-f]{12}$`)
)

// Decisions turns reviews into approvals and dispute decisions. Only reviews
// by approvers count, and dismissed reviews never do. An approval counts only
// when the review was submitted on the head commit, so a new push needs a
// new review. A dispute decision names one test and holds across pushes,
// because the agent changes that test only after the owner accepted it; the
// latest decision per test wins.
func Decisions(reviews []Review, approvers []int64, head string) finding.Decisions {
	d := finding.Decisions{Approved: map[string]finding.Approval{}, Disputes: map[string]finding.Dispute{}}
	for _, r := range reviews {
		if !slices.Contains(approvers, r.UserID) || r.State == "DISMISSED" || r.State == "PENDING" {
			continue
		}
		for _, m := range disputeLine.FindAllStringSubmatch(r.Body, -1) {
			d.Disputes[m[1]] = finding.Dispute{Test: m[1], Accept: m[2] == "accept", By: r.UserID, Login: r.Login}
		}
		if r.CommitID != head {
			continue
		}
		for _, m := range approveLine.FindAllStringSubmatch(r.Body, -1) {
			for _, id := range strings.FieldsFunc(m[1], func(r rune) bool { return r == ' ' || r == ',' || r == '\t' }) {
				if findingID.MatchString(id) {
					d.Approved[id] = finding.Approval{By: r.UserID, Login: r.Login, Via: "approve"}
				}
			}
		}
	}
	return d
}
