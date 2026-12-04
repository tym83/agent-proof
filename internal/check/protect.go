package check

import (
	"bytes"
	"fmt"
	"path"
	"regexp"
	"strings"

	"github.com/tym83/agent-proof/internal/diff"
	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/lang/actions"
	"github.com/tym83/agent-proof/internal/lang/golang"
	"github.com/tym83/agent-proof/internal/lang/typescript"
	"github.com/tym83/agent-proof/internal/policy"
)

const fixGate = "revert the change, or list the finding ID in the report for owner approval"

// gateFiles is AP-GATE-001: a change to a gate file of the base policy, or
// to a TestMain, which decides whether tests run at all.
func gateFiles(in *Input) ([]finding.Finding, error) {
	var out []finding.Finding
	for _, c := range in.Changes {
		pattern, ok := in.Policy.GateFile(c.Path)
		if !ok {
			pattern, ok = in.Policy.GateFile(c.OldPath)
		}
		if !ok {
			continue
		}
		line, scope := firstChange(c), ""
		if isMakefile(c.Path) {
			scope = makeTarget(in.Head, c, line)
		}
		msg := fmt.Sprintf("gate file %s (matches %q)", c.Status, pattern)
		if scope != "" {
			msg += ", target " + scope
		}
		f := newFinding("AP-GATE-001", c.Path, line, scope, changeCode(c), msg)
		f.Fix = fixGate
		out = append(out, f)
	}
	mains, err := testMainChanges(in)
	if err != nil {
		return nil, err
	}
	return append(out, mains...), nil
}

func testMainChanges(in *Input) ([]finding.Finding, error) {
	var out []finding.Finding
	for _, c := range in.Changes {
		if !golang.IsTestFile(c.Path) && !golang.IsTestFile(c.OldPath) {
			continue
		}
		base, err := in.Base.Go(c.OldPath)
		if err != nil {
			return nil, err
		}
		head, err := in.Head.Go(c.Path)
		if err != nil {
			return nil, err
		}
		baseCode, headCode, line := "", "", 0
		if base != nil && base.TestMain != nil {
			baseCode = base.TestMain.Code
		}
		if head != nil && head.TestMain != nil {
			headCode, line = head.TestMain.Code, head.TestMain.Line
		}
		if baseCode == headCode {
			continue
		}
		f := newFinding("AP-GATE-001", c.Path, line, golang.TestMainName, headCode, "TestMain changed; it decides which tests run and how the run exits")
		f.Fix = fixGate
		out = append(out, f)
	}
	return out, nil
}

// firstChange returns the first added line at head, or 0 when the change
// adds no lines and so has no head line to point at.
func firstChange(c diff.Change) int {
	if len(c.Added) > 0 {
		return c.Added[0].Number
	}
	return 0
}

// changeCode identifies a file change by its status and changed lines.
func changeCode(c diff.Change) string {
	var b strings.Builder
	b.WriteString(string(c.Status) + " " + c.OldPath + " " + c.Path + "\n")
	for _, l := range c.Removed {
		b.WriteString("-" + l.Text + "\n")
	}
	for _, l := range c.Added {
		b.WriteString("+" + l.Text + "\n")
	}
	return b.String()
}

func isMakefile(p string) bool {
	base := path.Base(p)
	return base == "Makefile" || base == "GNUmakefile" || strings.HasSuffix(base, ".mk")
}

var makeRule = regexp.MustCompile(`^([A-Za-z0-9_./%$(){}-]+)\s*:([^=]|$)`)

// makeTarget names the make rule that contains a changed line.
func makeTarget(head *Revision, c diff.Change, line int) string {
	if line == 0 || c.Status == diff.Deleted {
		return ""
	}
	data, ok, err := head.Read(c.Path)
	if err != nil || !ok {
		return ""
	}
	lines := bytes.Split(data, []byte("\n"))
	for i := min(line, len(lines)) - 1; i >= 0; i-- {
		if m := makeRule.FindSubmatch(lines[i]); m != nil {
			return string(m[1])
		}
	}
	return ""
}

// policyWeakened is AP-GATE-002: the head .agent-proof.yaml lets more
// through than the base one.
func policyWeakened(in *Input) ([]finding.Finding, error) {
	baseData, baseOK, err := in.Base.Read(policy.File)
	if err != nil {
		return nil, err
	}
	headData, headOK, err := in.Head.Read(policy.File)
	if err != nil {
		return nil, err
	}
	if baseOK == headOK && bytes.Equal(baseData, headData) {
		return nil, nil
	}
	fix := "keep the base policy, or list the finding ID in the report for owner approval"
	if baseOK && !headOK {
		f := newFinding("AP-GATE-002", policy.File, 0, "file", "removed", "policy file removed")
		f.Fix = fix
		return []finding.Finding{f}, nil
	}
	head, invalid := parseHeadPolicy(headData)
	if invalid != "" {
		f := newFinding("AP-GATE-002", policy.File, 0, "file", "invalid", "head policy is invalid: "+invalid)
		f.Fix = fix
		return []finding.Finding{f}, nil
	}
	var out []finding.Finding
	for _, w := range policy.Weakenings(in.Policy.Config, head) {
		f := newFinding("AP-GATE-002", policy.File, keyLine(headData, w.Key), w.Key, w.Value, "policy weakened: "+w.Message)
		f.Fix = fix
		out = append(out, f)
	}
	return out, nil
}

// keyLine finds the line of the top-level key that a dotted config key
// starts with.
func keyLine(data []byte, key string) int {
	top, _, _ := strings.Cut(key, ".")
	for i, l := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(l, top+":") {
			return i + 1
		}
	}
	return 0
}

// parseHeadPolicy parses the policy of the head; an invalid head policy is a
// finding, not an error, so it comes back as a message.
func parseHeadPolicy(data []byte) (policy.Config, string) {
	cfg, err := policy.Parse(data)
	if err != nil {
		return policy.Config{}, err.Error()
	}
	return cfg, ""
}

// harnessLoosened is AP-CI-001: continue-on-error, `|| true` in a test or
// lint step, --no-verify, or an action not pinned by SHA added to a
// workflow.
func harnessLoosened(in *Input) ([]finding.Finding, error) {
	var out []finding.Finding
	for _, c := range in.present() {
		if !actions.IsWorkflow(c.Path) {
			continue
		}
		headItems, err := workflowItems(in.Head, c.Path)
		if err != nil {
			return nil, err
		}
		baseItems, err := workflowItems(in.Base, c.OldPath)
		if err != nil {
			return nil, err
		}
		have := map[string]int{}
		for _, it := range baseItems {
			have[it.Kind+"\x00"+it.Code]++
		}
		for _, it := range headItems {
			key := it.Kind + "\x00" + it.Code
			if have[key] > 0 {
				have[key]--
				continue
			}
			f := newFinding("AP-CI-001", c.Path, it.Line, it.Where, it.Code, ciMessage(it))
			f.Fix = ciFix(it.Kind)
			out = append(out, f)
		}
	}
	return out, nil
}

func workflowItems(rev *Revision, p string) ([]actions.Item, error) {
	data, ok, err := rev.Read(p)
	if err != nil || !ok {
		return nil, err
	}
	// A workflow that does not parse fails in GitHub itself; it has no items
	// to compare.
	items, _ := actions.Analyze(data)
	return items, nil
}

func ciMessage(it actions.Item) string {
	switch it.Kind {
	case actions.KindContinueOnError:
		return "continue-on-error added in " + it.Where
	case actions.KindOrTrue:
		return "`|| true` added to a test or lint step in " + it.Where
	case actions.KindNoVerify:
		return "--no-verify added in " + it.Where
	default:
		return "action not pinned to a commit SHA in " + it.Where + ": " + it.Code
	}
}

func ciFix(kind string) string {
	switch kind {
	case actions.KindUnpinned:
		return "pin the action to a full commit SHA with the tag in a comment: uses: owner/repo@<sha> # v1.2.3"
	default:
		return "let the step fail; fix the cause instead of hiding it"
	}
}

var noqa = regexp.MustCompile(`#\s*noqa\b(:\s*([A-Z0-9, ]+))?(.*)$`)

// suppressions is AP-SUPP-001: a new lint suppression without a linter name
// and a reason, or one that switches off every linter.
func suppressions(in *Input) ([]finding.Finding, error) {
	var out []finding.Finding
	for _, c := range in.present() {
		if isVendored(c.Path) {
			continue
		}
		var check func(string) string
		switch {
		case golang.IsSource(c.Path):
			check = golang.SuppressionProblem
		case typescript.IsSource(c.Path):
			check = typescript.SuppressionProblem
		case strings.HasSuffix(c.Path, ".py"):
			check = noqaProblem
		default:
			continue
		}
		for _, l := range c.Added {
			if problem := check(l.Text); problem != "" {
				f := newFinding("AP-SUPP-001", c.Path, l.Number, "", strings.TrimSpace(l.Text), problem)
				f.Fix = "name the linter and give the reason, for example //nolint:gosec // G204: fixed binary path; or fix the code"
				out = append(out, f)
			}
		}
	}
	return out, nil
}

func noqaProblem(line string) string {
	m := noqa.FindStringSubmatch(line)
	if m == nil {
		return ""
	}
	if strings.TrimSpace(m[2]) == "" {
		return "# noqa without a rule code"
	}
	if strings.Trim(strings.TrimSpace(m[3]), "#-: ") == "" {
		return "# noqa: " + strings.TrimSpace(m[2]) + " without a reason"
	}
	return ""
}
