package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/tym83/agent-proof/internal/adopt"
	"github.com/tym83/agent-proof/internal/engine"
	"github.com/tym83/agent-proof/internal/policy"
	"github.com/tym83/agent-proof/internal/rules"
	"github.com/tym83/agent-proof/internal/scan"
)

// staleBacklog is the age after which graduate warns that the backlog
// issue may not reflect the code.
const staleBacklog = 14 * 24 * time.Hour

func runGraduate(ctx context.Context, e env, o *options, args []string) (int, error) {
	if len(args) > 0 {
		return 0, usagef("unexpected arguments %q", args)
	}
	rng, err := engine.ScanRange(ctx, o.dir, "", "")
	if err != nil {
		return 0, err
	}
	data, err := os.ReadFile(filepath.Join(rng.Root, policy.File))
	if err != nil {
		return 0, usagef("read %s: %v; run agent-proof init first", policy.File, err)
	}
	cfg, err := policy.Parse(data)
	if err != nil {
		return 0, usageError{msg: err.Error()}
	}
	if cfg.EnforcementMode() != policy.Advisory {
		fmt.Fprintf(e.stdout, "%s already sets enforcement: %s; there is nothing to graduate.\n", policy.File, cfg.EnforcementMode())
		return exitClean, nil
	}
	body, err := readBacklog(ctx, rng.Root, o.backlogFile)
	if err != nil {
		return 0, err
	}
	st, err := scan.ParseState(body)
	if err != nil {
		return 0, err
	}
	latest, ok := st.Latest()
	if !ok {
		return 0, usagef("the backlog has no counts yet; run the agent-proof backlog workflow (gh workflow run agent-proof-backlog.yml) and try again")
	}
	limit := cfg.MaxBacklog()
	fmt.Fprintf(e.stdout, "Backlog of %s: %d findings in existing code; graduation.maxBacklog is %d.\n", latest.Date, latest.Total, limit)
	if day, err := time.Parse(time.DateOnly, latest.Date); err == nil && time.Since(day) > staleBacklog {
		fmt.Fprintf(e.stdout, "note: the backlog is older than %d days; run the backlog workflow first if the code changed since.\n", int(staleBacklog.Hours()/24))
	}
	if latest.Total > limit {
		fmt.Fprintf(e.stdout, "Not ready: %d findings must go before the repository can switch to enforce mode. The backlog issue lists them by rule.\n", latest.Total-limit)
		return exitFindings, nil
	}
	if o.check {
		fmt.Fprintln(e.stdout, "Ready to graduate: run agent-proof graduate without --check to switch to enforce mode.")
		return exitClean, nil
	}
	note := fmt.Sprintf("graduated %s with a backlog of %d (limit %d)", time.Now().UTC().Format(time.DateOnly), latest.Total, limit)
	if _, err := adopt.Graduate(rng.Root, note); err != nil {
		return 0, err
	}
	fmt.Fprintf(e.stdout, `Switched %s to enforcement: strict.
Commit the change in a pull request. Changing the policy is a gate-file change
(AP-GATE-002), so an approver's review clears it; it takes effect after merge.
Then apply the ruleset that makes the gate binding:

gh api -X POST repos/OWNER/REPO/rulesets --input - <<'EOF'
%s
EOF
`, policy.File, adopt.Ruleset())
	return exitClean, nil
}

func readBacklog(ctx context.Context, root, file string) (string, error) {
	if file == "" {
		return backlogIssue(ctx, root)
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return "", usagef("read --backlog: %v", err)
	}
	return string(b), nil
}

// backlogIssue reads the body of the open backlog issue through gh.
func backlogIssue(ctx context.Context, dir string) (string, error) {
	search := `"` + scan.BacklogTitle + `" in:title`
	cmd := exec.CommandContext(ctx, "gh", "issue", "list", "--state", "open", "--search", search, "--json", "title,body", "--limit", "20")
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("gh issue list: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	var issues []struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.Unmarshal(out, &issues); err != nil {
		return "", fmt.Errorf("gh issue list: %w", err)
	}
	for _, is := range issues {
		if is.Title == scan.BacklogTitle {
			return is.Body, nil
		}
	}
	return "", usagef("no open issue titled %q; the agent-proof backlog workflow creates it (gh workflow run agent-proof-backlog.yml), or pass --backlog <file>", scan.BacklogTitle)
}

// workingPolicy returns the policy the agent sees: the working tree's
// .agent-proof.yaml when it parses, else HEAD's, else the built-in default.
func workingPolicy(ctx context.Context, dir string) (*policy.Policy, error) {
	rng, err := engine.ScanRange(ctx, dir, "", "")
	if err != nil {
		// A repository without commits still gets the built-in policy.
		return policy.New(policy.Config{}, policy.Source{Builtin: true})
	}
	data, err := os.ReadFile(filepath.Join(rng.Root, policy.File))
	if err != nil {
		return rng.Policy, nil //nolint:nilerr // no policy in the working tree: HEAD's applies
	}
	cfg, err := policy.Parse(data)
	if err != nil {
		return rng.Policy, nil //nolint:nilerr // an invalid working-tree policy is the gate's finding, not the digest's
	}
	return policy.New(cfg, policy.Source{Rev: "worktree"})
}

// digest renders the policy and the rules that matter for a task, for the
// agent to read before it writes code. limit caps each list of rules.
func digest(ctx context.Context, dir string, task rules.Task, limit int) (string, error) {
	p, err := workingPolicy(ctx, dir)
	if err != nil {
		return "", err
	}
	reg, err := registry()
	if err != nil {
		return "", err
	}
	task.Languages = append(task.Languages, p.Config.Languages...)
	sections := rules.Relevant(task)
	var b strings.Builder
	writePolicyDigest(&b, p)
	writeSections(&b, sections)
	var enforced, judged []rules.Rule
	for _, r := range reg.InSections(sections) {
		if r.Enforced() {
			enforced = append(enforced, r)
		} else {
			judged = append(judged, r)
		}
	}
	writeRules(&b, "Rules CI and the hooks enforce:", enforced, limit)
	writeRules(&b, "Rules reviewers judge:", judged, limit)
	b.WriteString("`agent-proof explain <ID>` prints why a rule exists and how to fix a finding.\n")
	return b.String(), nil
}

func writePolicyDigest(b *strings.Builder, p *policy.Policy) {
	fmt.Fprintf(b, "agent-proof policy: enforcement %s", p.Enforcement())
	if p.Enforcement() == policy.Advisory {
		b.WriteString(" (CI reports findings and does not fail, but new findings on the lines you change still have to be fixed)")
	}
	fmt.Fprintf(b, "; a pull request changes at most %d lines", p.PRChangedLines())
	if c := p.Config.Verify.Command; c != "" {
		fmt.Fprintf(b, "; verify with `%s`", c)
	}
	b.WriteString(".\n")
	b.WriteString("Gate files need the owner's approval to change: " + strings.Join(policy.BuiltinGateFiles[:8], ", ") +
		" and the rest that `agent-proof config` lists. Never weaken a test, a linter config or CI to get green.\n")
	b.WriteString("Before you push, run `agent-proof check --local`: the CI linters and scanners on your diff, plus the gate. " +
		"Findings in existing code are listed in the issue \"" + scan.BacklogTitle + "\".\n")
}

func writeSections(b *strings.Builder, sections []int) {
	v, _ := buildVersion()
	var names []string
	for _, s := range rules.Sections {
		if slices.Contains(sections, s.Number) {
			names = append(names, fmt.Sprintf("%d %s (%s)", s.Number, s.Title, s.File))
		}
	}
	fmt.Fprintf(b, "Principles for this task (https://github.com/tym83/agent-proof/tree/v%s/principles): %s.\n", v, strings.Join(names, ", "))
}

func writeRules(b *strings.Builder, title string, list []rules.Rule, limit int) {
	if len(list) == 0 {
		return
	}
	b.WriteString(title + "\n")
	for i, r := range list {
		if i == limit {
			fmt.Fprintf(b, "  and %d more (agent-proof rules)\n", len(list)-i)
			break
		}
		fmt.Fprintf(b, "  %-12s %s\n", r.ID, r.Title)
	}
}

func runDigest(ctx context.Context, e env, o *options, args []string) (int, error) {
	var task rules.Task
	switch len(args) {
	case 0:
	case 1:
		data, err := os.ReadFile(args[0])
		if err != nil {
			return 0, usagef("read brief: %v", err)
		}
		task.Text = string(data)
		task.Paths = rules.PathsIn(task.Text)
	default:
		return 0, usagef("want at most one brief")
	}
	text, err := digest(ctx, o.dir, task, o.limit)
	if err != nil {
		return 0, err
	}
	fmt.Fprint(e.stdout, text)
	return exitClean, nil
}
