package finding

import "strings"

// Decisions are what approvers said in pull request reviews.
type Decisions struct {
	// Approved maps finding IDs to the approval that lists them. Only
	// reviews on the current head commit count.
	Approved map[string]Approval
	// Disputes maps a test name to the latest dispute decision for it.
	Disputes map[string]Dispute
}

// Dispute is an approver's answer to a TEST_DISPUTE.
type Dispute struct {
	Test   string `json:"test"`
	Accept bool   `json:"accept"`
	By     int64  `json:"by"`
	Login  string `json:"login,omitempty"`
}

// disputableRules are the rules about changes to one existing test; an
// accepted dispute for that test approves them.
var disputableRules = map[string]bool{
	"AP-TEST-001": true,
	"AP-TEST-002": true,
	"AP-TEST-004": true,
	"AP-TEST-010": true,
}

// Apply marks findings cleared by the decisions and returns the approved IDs
// that matched no finding, so a run can say an approval is stale.
func Apply(fs []Finding, d Decisions) []string {
	used := map[string]bool{}
	for i := range fs {
		f := &fs[i]
		if a, ok := d.Approved[f.ID]; ok {
			f.Approval = &a
			used[f.ID] = true
			continue
		}
		if !disputableRules[f.Rule] || f.Test == "" {
			continue
		}
		for _, dis := range d.Disputes {
			if dis.Accept && sameTest(dis.Test, f.Test) {
				f.Approval = &Approval{By: dis.By, Login: dis.Login, Via: "dispute"}
				break
			}
		}
	}
	var unused []string
	for id := range d.Approved {
		if !used[id] {
			unused = append(unused, id)
		}
	}
	return unused
}

// sameTest reports whether a disputed test name covers a finding's test. A
// dispute on TestX covers its subtests; a package prefix ("dir.TestX") is
// ignored because findings name tests as they appear in code.
func sameTest(disputed, test string) bool {
	if i := strings.LastIndex(disputed, "."); i >= 0 && strings.HasPrefix(disputed[i+1:], "Test") {
		disputed = disputed[i+1:]
	}
	return test == disputed || strings.HasPrefix(test, disputed+"/")
}
