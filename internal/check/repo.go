package check

import (
	"encoding/json"
	"strings"

	"github.com/tym83/agent-proof/internal/approval"
	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/policy"
)

// VerdictCheck is the required status check the ruleset must name.
const VerdictCheck = "agent-proof / verdict"

// codeownersPaths are the places GitHub reads CODEOWNERS from, in its order.
var codeownersPaths = []string{".github/CODEOWNERS", "CODEOWNERS", "docs/CODEOWNERS"}

// mustOwn are sample gate paths that CODEOWNERS must give an owner.
var mustOwn = []string{policy.File, ".github/workflows/agent-proof.yml"}

const fixRepo = "apply the ruleset printed by agent-proof init and add CODEOWNERS entries for the gate files"

// repoEnforced is AP-REPO-001: the base branch lacks a ruleset that requires
// the verdict and code-owner review with stale approvals dismissed and no
// force pushes, or CODEOWNERS does not cover the gate files.
func repoEnforced(in *Input) ([]finding.Finding, error) {
	if in.RepoRules == nil {
		return nil, skip("no GitHub API access (GH_TOKEN and GITHUB_REPOSITORY) or no pull request (--pr)")
	}
	var out []finding.Finding
	for _, m := range missingRules(in.RepoRules) {
		f := newFinding("AP-REPO-001", "", 0, "ruleset", m, "base branch ruleset lacks a "+m)
		f.Fix = fixRepo
		out = append(out, f)
	}
	owners, file, err := codeowners(in.Base)
	if err != nil {
		return nil, err
	}
	if owners == nil {
		f := newFinding("AP-REPO-001", "", 0, "CODEOWNERS", "missing", "no CODEOWNERS file at the base commit")
		f.Fix = fixRepo
		return append(out, f), nil
	}
	for _, p := range mustOwn {
		if !owners.owned(p) {
			f := newFinding("AP-REPO-001", file, 0, "CODEOWNERS", p, "CODEOWNERS gives no owner to "+p)
			f.Fix = fixRepo
			out = append(out, f)
		}
	}
	return out, nil
}

// missingRules names the parts of the required ruleset that the branch
// rules lack.
func missingRules(rules []approval.Rule) []string {
	hasCheck, hasPR, noForce := false, false, false
	for _, r := range rules {
		switch r.Type {
		case "required_status_checks":
			hasCheck = hasCheck || requiresVerdict(r.Parameters)
		case "pull_request":
			var p struct {
				CodeOwner bool `json:"require_code_owner_review"`
				Dismiss   bool `json:"dismiss_stale_reviews_on_push"`
			}
			hasPR = hasPR || json.Unmarshal(r.Parameters, &p) == nil && p.CodeOwner && p.Dismiss
		case "non_fast_forward":
			noForce = true
		}
	}
	var missing []string
	if !hasCheck {
		missing = append(missing, "required status check "+VerdictCheck)
	}
	if !hasPR {
		missing = append(missing, "pull request rule with required code-owner review and dismissal of stale approvals")
	}
	if !noForce {
		missing = append(missing, "rule blocking force pushes")
	}
	return missing
}

// requiresVerdict reports whether required status checks include the
// verdict. A reusable workflow's check is named "<caller job> / verdict".
func requiresVerdict(params json.RawMessage) bool {
	var p struct {
		Checks []struct {
			Context string `json:"context"`
		} `json:"required_status_checks"`
	}
	if json.Unmarshal(params, &p) != nil {
		return false
	}
	for _, c := range p.Checks {
		if c.Context == VerdictCheck || strings.HasSuffix(c.Context, "/ verdict") {
			return true
		}
	}
	return false
}

type ownerRule struct {
	glob   policy.Glob
	owners int
}

type ownerRules []ownerRule

// owned applies GitHub's rule: the last matching pattern decides, and a
// pattern without owners removes ownership.
func (rs ownerRules) owned(p string) bool {
	owned := false
	for _, r := range rs {
		if r.glob.Match(p) {
			owned = r.owners > 0
		}
	}
	return owned
}

func codeowners(rev *Revision) (ownerRules, string, error) {
	for _, p := range codeownersPaths {
		data, ok, err := rev.Read(p)
		if err != nil {
			return nil, "", err
		}
		if !ok {
			continue
		}
		rules := ownerRules{}
		for line := range strings.SplitSeq(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) == 0 || strings.HasPrefix(fields[0], "#") {
				continue
			}
			pattern := fields[0]
			if pattern == "*" {
				pattern = "**"
			}
			g, err := policy.CompileGlob(pattern)
			if err != nil {
				continue
			}
			rules = append(rules, ownerRule{glob: g, owners: len(fields) - 1})
		}
		return rules, p, nil
	}
	return nil, "", nil
}
