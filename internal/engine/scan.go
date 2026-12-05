package engine

import (
	"context"

	"github.com/tym83/agent-proof/internal/diff"
	"github.com/tym83/agent-proof/internal/policy"
)

// Range is what the scanners need from a revision range: the repository
// root, the lines the change adds and the policy that judges it.
type Range struct {
	Root string
	// BaseCommit is empty when there is no base: a push or scheduled run.
	BaseCommit string
	// Changed maps a path to the line numbers the change adds; nil without
	// a base.
	Changed map[string]map[int]bool
	// Policy is the policy that judges the range: the base commit's, with
	// the head's enforcement mode for an adoption change.
	Policy   *policy.Policy
	Adoption bool
}

// ScanRange resolves base..head like the verdict does. An empty base means
// no change: the policy is read from head and every finding is debt.
func ScanRange(ctx context.Context, dir, base, head string) (*Range, error) {
	repo, err := diff.Open(ctx, dir)
	if err != nil {
		return nil, err
	}
	if base == "" {
		return headOnly(ctx, repo, head)
	}
	return rangeOf(ctx, repo, Options{Dir: dir, Base: base, Head: head})
}

// ScanWorktree resolves base..working tree, uncommitted and untracked files
// included, as the local gate does. An empty base is the merge base with the
// remote default branch.
func ScanWorktree(ctx context.Context, dir, base string) (*Range, error) {
	repo, err := diff.Open(ctx, dir)
	if err != nil {
		return nil, err
	}
	return rangeOf(ctx, repo, Options{Dir: dir, Base: base, Worktree: true})
}

func headOnly(ctx context.Context, repo *diff.Repo, head string) (*Range, error) {
	if head == "" {
		head = "HEAD"
	}
	commit, err := repo.Resolve(ctx, head)
	if err != nil {
		return nil, &UsageError{Msg: err.Error()}
	}
	tree, err := repo.Tree(ctx, commit)
	if err != nil {
		return nil, err
	}
	defer tree.Close()
	p, err := policy.Load(tree.Read, commit)
	if err != nil {
		return nil, err
	}
	return &Range{Root: repo.Dir(), Policy: p}, nil
}

func rangeOf(ctx context.Context, repo *diff.Repo, opts Options) (*Range, error) {
	r, err := resolve(ctx, repo, opts)
	if err != nil {
		return nil, err
	}
	defer r.close()
	changed := map[string]map[int]bool{}
	for _, c := range r.changes {
		if c.Status == diff.Deleted {
			continue
		}
		lines := map[int]bool{}
		for _, l := range c.Added {
			lines[l.Number] = true
		}
		changed[c.Path] = lines
	}
	return &Range{Root: repo.Dir(), BaseCommit: r.baseCommit, Changed: changed, Policy: r.policy, Adoption: r.adoption}, nil
}

// BaseWorktree checks the base revision out into a temporary worktree.
func BaseWorktree(ctx context.Context, dir, rev string) (string, func(), error) {
	repo, err := diff.Open(ctx, dir)
	if err != nil {
		return "", nil, err
	}
	return repo.AddWorktree(ctx, rev)
}
