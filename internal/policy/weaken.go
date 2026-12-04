package policy

import (
	"fmt"
	"slices"
	"strconv"
)

// Weakening is one way the head policy is looser than the base policy.
type Weakening struct {
	// Key is the config key, for example "exclude" or "disable".
	Key string
	// Value is the entry that changed, used to tell findings apart.
	Value   string
	Message string
}

// Weakenings compares the base policy with the head policy and returns every
// change that lets more through: a rule disabled or its disable extended, an
// exclude added, a gate-file pattern removed, a limit raised, an approver
// added, the verify command changed, or a language removed. A change of the
// enforcement mode is reported in both directions: strict to advisory lets
// findings through, and advisory to strict is still the owner's decision.
func Weakenings(base, head Config) []Weakening {
	var out []Weakening
	if b, h := base.EnforcementMode(), head.EnforcementMode(); b != h {
		out = append(out, Weakening{
			Key: "enforcement", Value: h,
			Message: fmt.Sprintf("enforcement changed from %s to %s", b, h),
		})
	}
	for _, d := range head.Disable {
		if !slices.Contains(base.Disable, d) {
			out = append(out, Weakening{
				Key: "disable", Value: d.Rule + "@" + d.Until,
				Message: fmt.Sprintf("rule %s disabled until %s (%s)", d.Rule, d.Until, d.Reason),
			})
		}
	}
	for _, e := range head.Exclude {
		if !slices.Contains(base.Exclude, e) {
			out = append(out, Weakening{Key: "exclude", Value: e, Message: fmt.Sprintf("exclude widened with %q", e)})
		}
	}
	for _, g := range base.GateFiles {
		if !slices.Contains(head.GateFiles, g) {
			out = append(out, Weakening{Key: "gateFiles", Value: g, Message: fmt.Sprintf("gate file pattern %q removed", g)})
		}
	}
	if b, h := effectiveLimit(base), effectiveLimit(head); h > b {
		out = append(out, Weakening{
			Key: "limits.prChangedLines", Value: strconv.Itoa(h),
			Message: fmt.Sprintf("limits.prChangedLines raised from %d to %d", b, h),
		})
	}
	for _, a := range head.Approvers {
		if !slices.Contains(base.Approvers, a) {
			out = append(out, Weakening{Key: "approvers", Value: strconv.FormatInt(a, 10), Message: fmt.Sprintf("approver %d added", a)})
		}
	}
	if base.Verify.Command != head.Verify.Command {
		out = append(out, Weakening{
			Key: "verify.command", Value: head.Verify.Command,
			Message: fmt.Sprintf("verify.command changed from %q to %q", base.Verify.Command, head.Verify.Command),
		})
	}
	for _, l := range base.Languages {
		if !slices.Contains(head.Languages, l) {
			out = append(out, Weakening{Key: "languages", Value: l, Message: fmt.Sprintf("language %s removed", l)})
		}
	}
	return out
}

func effectiveLimit(c Config) int {
	if c.Limits.PRChangedLines > 0 {
		return c.Limits.PRChangedLines
	}
	return DefaultPRChangedLines
}
