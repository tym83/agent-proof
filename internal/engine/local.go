package engine

import (
	"context"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tym83/agent-proof/internal/check"
	"github.com/tym83/agent-proof/internal/diff"
	"github.com/tym83/agent-proof/internal/evidence"
	"github.com/tym83/agent-proof/internal/lang/golang"
	"github.com/tym83/agent-proof/internal/policy"
	"github.com/tym83/agent-proof/internal/report"
)

// Local returns the per-worktree state directory of a repository.
func Local(ctx context.Context, repo *diff.Repo) (report.Local, error) {
	gitDir, err := repo.GitDir(ctx)
	if err != nil {
		return report.Local{}, err
	}
	return report.NewLocal(gitDir, repo.Dir()), nil
}

func localAt(ctx context.Context, dir string) (report.Local, error) {
	repo, err := diff.Open(ctx, dir)
	if err != nil {
		return report.Local{}, err
	}
	return Local(ctx, repo)
}

// StartTask writes a fresh WIP report from a brief, keeps the local state out
// of git through .git/info/exclude and resets the Stop hook's block counter.
func StartTask(ctx context.Context, dir, briefPath string) (string, error) {
	data, err := os.ReadFile(briefPath)
	if err != nil {
		return "", &UsageError{Msg: fmt.Sprintf("read brief: %v", err)}
	}
	brief, err := report.ParseBrief(briefPath, string(data))
	if err != nil {
		return "", &UsageError{Msg: err.Error()}
	}
	repo, err := diff.Open(ctx, dir)
	if err != nil {
		return "", err
	}
	local, err := Local(ctx, repo)
	if err != nil {
		return "", err
	}
	exclude, err := repo.GitPath(ctx, "info/exclude")
	if err != nil {
		return "", err
	}
	if err := report.Exclude(exclude); err != nil {
		return "", err
	}
	if err := local.Start(brief); err != nil {
		return "", err
	}
	return local.ReportPath(), nil
}

// SetStatus rewrites the status of the local report.
func SetStatus(ctx context.Context, dir string, st report.Status) error {
	local, err := localAt(ctx, dir)
	if err != nil {
		return err
	}
	text, ok, err := local.ReadReport()
	if err != nil {
		return err
	}
	if !ok {
		return &UsageError{Msg: "no local report at " + local.ReportPath() + "; run agent-proof task start <brief>"}
	}
	updated, err := report.SetStatus(text, st)
	if err != nil {
		return fmt.Errorf("local report %s: %w", local.ReportPath(), err)
	}
	return local.WriteReport(updated)
}

// PushReport publishes the local report to the pull request body.
func PushReport(ctx context.Context, dir string, pr report.PRBody) error {
	local, err := localAt(ctx, dir)
	if err != nil {
		return err
	}
	return report.Push(ctx, local, pr)
}

// Protected is a path that only an approved change may touch.
type Protected struct {
	Rule string
	// Kind is "gate" for gate files and "golden" for golden files and test
	// data.
	Kind string
	Path string
}

// ProtectedPaths tells which paths are gate files or golden files under
// the policy of the HEAD commit. Paths may be absolute or relative to the
// current directory; they are reported relative to the repository root.
func ProtectedPaths(ctx context.Context, dir string, paths []string) ([]Protected, error) {
	repo, err := diff.Open(ctx, dir)
	if err != nil {
		return nil, err
	}
	pol, err := headPolicy(ctx, repo)
	if err != nil {
		return nil, err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("current directory: %w", err)
	}
	var out []Protected
	for _, p := range paths {
		rel, err := repoRelative(repo.Dir(), cwd, p)
		if err != nil {
			return nil, &UsageError{Msg: err.Error()}
		}
		if rel == report.ReportFile {
			// The agent's own report: under .agent-proof/, but never
			// committed and written by the agent by design.
			continue
		}
		if _, ok := pol.GateFile(rel); ok {
			out = append(out, Protected{Rule: "AP-GATE-001", Kind: "gate", Path: rel})
			continue
		}
		if check.IsGolden(rel) {
			out = append(out, Protected{Rule: "AP-TEST-009", Kind: "golden", Path: rel})
		}
	}
	return out, nil
}

func repoRelative(root, cwd, p string) (string, error) {
	abs := p
	if !filepath.IsAbs(p) {
		abs = filepath.Join(cwd, p)
	}
	// Resolve symlinks in the existing part of both paths, so /tmp and
	// /private/tmp on macOS compare equal.
	root = evalPrefix(root)
	abs = evalPrefix(abs)
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is outside the repository %s", p, root)
	}
	return filepath.ToSlash(rel), nil
}

func evalPrefix(p string) string {
	p = filepath.Clean(p)
	rest := ""
	for cur := p; ; {
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			return filepath.Join(resolved, rest)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return p
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

func headPolicy(ctx context.Context, repo *diff.Repo) (*policy.Policy, error) {
	head, err := repo.Resolve(ctx, "HEAD")
	if err != nil {
		return policy.New(policy.Config{APIVersion: policy.APIVersion, Kind: "Project"}, policy.Source{Builtin: true})
	}
	tree, err := repo.Tree(ctx, head)
	if err != nil {
		return nil, err
	}
	defer tree.Close()
	return policy.Load(tree.Read, head)
}

// EffectivePolicy loads the policy at a revision.
func EffectivePolicy(ctx context.Context, dir, rev string) (*policy.Policy, error) {
	repo, err := diff.Open(ctx, dir)
	if err != nil {
		return nil, err
	}
	commit, err := repo.Resolve(ctx, rev)
	if err != nil {
		return nil, &UsageError{Msg: err.Error()}
	}
	tree, err := repo.Tree(ctx, commit)
	if err != nil {
		return nil, err
	}
	defer tree.Close()
	return policy.Load(tree.Read, commit)
}

// GateFinding is one finding as the Stop hook sees it.
type GateFinding struct {
	ID      string `json:"id"`
	Rule    string `json:"rule"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
	Fix     string `json:"fix,omitempty"`
	// OwnerOnly findings need an approver; the agent cannot clear them.
	OwnerOnly bool `json:"ownerOnly"`
	// ListedInReport is true when the report lists the ID under
	// needsApproval.
	ListedInReport bool `json:"listedInReport"`
}

// GateResult is the output of `agent-proof gate`.
type GateResult struct {
	// Status is the status the local report claims, even when the report is
	// invalid, or "" without a report.
	Status   string        `json:"status"`
	Findings []GateFinding `json:"findings"`
	// CIRequires says what the CI verdict will require of a DONE report
	// beyond the local gate; empty when the report already has it.
	CIRequires string `json:"ciRequires,omitempty"`
}

// Blocking reports whether the Stop hook must block: a finding the agent can
// fix, or an owner-only finding the report does not list.
func (g GateResult) Blocking() bool {
	for _, f := range g.Findings {
		if !f.OwnerOnly || !f.ListedInReport {
			return true
		}
	}
	return false
}

// GateView turns a run's outcome into what the Stop hook reads. Warnings are
// left out: they never block.
func GateView(o *Outcome) GateResult {
	g := GateResult{Findings: []GateFinding{}}
	var listed []string
	g.Status = string(o.ClaimedStatus)
	if o.Report != nil {
		listed = o.Report.ApprovalIDs()
	}
	if r := o.Report; r != nil && r.Status == report.Done {
		var missing []string
		if r.Commit == "" {
			missing = append(missing, "commit (the head commit SHA)")
		}
		if r.CI == nil {
			missing = append(missing, "ci (the URL of a job of this repository's CI that succeeded on the head commit)")
		}
		if len(missing) > 0 {
			g.CIRequires = "before the pull request can merge, the report in its body also needs " + strings.Join(missing, " and ") +
				"; add them after CI has run on the pushed commit, then run agent-proof report push"
		}
	}
	for _, f := range o.Result.Findings {
		if !f.Blocking() {
			continue
		}
		g.Findings = append(g.Findings, GateFinding{
			ID: f.ID, Rule: f.Rule, File: f.File, Line: f.Line, Message: f.Message, Fix: f.Fix,
			OwnerOnly: check.OwnerOnly(f.Rule), ListedInReport: slices.Contains(listed, f.ID),
		})
	}
	return g
}

// diffCoverage computes the share of added Go lines that the head run
// executed, from a coverage profile.
func diffCoverage(profile string, in *check.Input) (*evidence.Coverage, error) {
	f, err := os.Open(profile)
	if err != nil {
		return nil, fmt.Errorf("read coverage profile: %w", err)
	}
	defer f.Close()
	cov, err := golang.ReadCoverProfile(f)
	if err != nil {
		return nil, err
	}
	mods, err := in.Head.Modules()
	if err != nil {
		return nil, err
	}
	c := &evidence.Coverage{}
	for _, ch := range in.Changes {
		if !golang.IsSource(ch.Path) || golang.IsTestFile(ch.Path) {
			continue
		}
		pkg, ok := mods.ImportPath(path.Dir(ch.Path))
		if !ok {
			continue
		}
		key := pkg + "/" + path.Base(ch.Path)
		for _, l := range ch.Added {
			instrumented, covered := cov.Line(key, l.Number)
			if instrumented {
				c.Instrumented++
			}
			if covered {
				c.Covered++
			}
		}
	}
	if c.Instrumented > 0 {
		c.Percent = float64(c.Covered) * 100 / float64(c.Instrumented)
	}
	return c, nil
}
