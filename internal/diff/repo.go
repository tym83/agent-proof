// Package diff is the only package that runs git. It resolves revisions,
// lists the changes between two revisions with their added and removed lines,
// snapshots the working tree and reads files at a revision.
package diff

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Repo is a git working tree.
type Repo struct {
	dir string
}

// Open returns the repository that contains dir.
func Open(ctx context.Context, dir string) (*Repo, error) {
	r := &Repo{dir: dir}
	out, err := r.git(ctx, nil, "rev-parse", "--show-toplevel")
	if err != nil {
		return nil, fmt.Errorf("open git repository at %s: %w", dir, err)
	}
	r.dir = strings.TrimSpace(string(out))
	return r, nil
}

// Dir returns the top-level directory of the working tree.
func (r *Repo) Dir() string { return r.dir }

// Resolve returns the full object name of a revision. The revision may name a
// commit or a tree, as returned by Snapshot.
func (r *Repo) Resolve(ctx context.Context, rev string) (string, error) {
	out, err := r.git(ctx, nil, "rev-parse", "--verify", "--quiet", "--end-of-options", rev)
	if err != nil {
		return "", fmt.Errorf("resolve revision %q: %w", rev, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// DefaultBase returns the merge base of head with the remote default branch:
// origin/HEAD when it is set, otherwise the first of origin/main,
// origin/master, main and master that exists.
func (r *Repo) DefaultBase(ctx context.Context, head string) (string, error) {
	candidates := []string{"origin/main", "origin/master", "main", "master"}
	if out, err := r.git(ctx, nil, "symbolic-ref", "--quiet", "refs/remotes/origin/HEAD"); err == nil {
		candidates = append([]string{strings.TrimSpace(string(out))}, candidates...)
	}
	for _, c := range candidates {
		if _, err := r.Resolve(ctx, c); err != nil {
			continue
		}
		out, err := r.git(ctx, nil, "merge-base", c, head)
		if err != nil {
			return "", fmt.Errorf("merge base of %s and %s: %w", c, head, err)
		}
		return strings.TrimSpace(string(out)), nil
	}
	return "", errors.New("no default branch found (tried origin/HEAD, origin/main, origin/master, main, master); pass --base")
}

// GitDir returns the absolute git directory of this working tree. For a
// linked worktree it is the per-worktree directory, so local state of one
// worktree never leaks into another.
func (r *Repo) GitDir(ctx context.Context) (string, error) {
	out, err := r.git(ctx, nil, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", fmt.Errorf("find git directory: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// GitPath returns the absolute path of a file in the git directory, such as
// info/exclude, resolved the way git resolves it for this worktree.
func (r *Repo) GitPath(ctx context.Context, name string) (string, error) {
	out, err := r.git(ctx, nil, "rev-parse", "--path-format=absolute", "--git-path", name)
	if err != nil {
		return "", fmt.Errorf("find %s in the git directory: %w", name, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// Snapshot writes the working tree, including untracked files that are not
// ignored, to a tree object and returns its name. Paths matching the exclude
// pathspecs are left out even when git does not ignore them. It uses a
// temporary index, so the real index and the working tree are left untouched.
func (r *Repo) Snapshot(ctx context.Context, exclude ...string) (string, error) {
	tmp, err := os.MkdirTemp("", "agent-proof-index-")
	if err != nil {
		return "", fmt.Errorf("snapshot working tree: %w", err)
	}
	defer os.RemoveAll(tmp)
	index := filepath.Join(tmp, "index")

	out, err := r.git(ctx, nil, "rev-parse", "--path-format=absolute", "--git-path", "index")
	if err != nil {
		return "", fmt.Errorf("snapshot working tree: %w", err)
	}
	// Starting from a copy of the real index keeps its stat cache, so git
	// hashes only the files that changed.
	if data, err := os.ReadFile(strings.TrimSpace(string(out))); err == nil {
		if err := os.WriteFile(index, data, 0o600); err != nil { //nolint:gosec // G703: index is a file in our own temporary directory
			return "", fmt.Errorf("snapshot working tree: %w", err)
		}
	}
	env := []string{"GIT_INDEX_FILE=" + index}
	if _, err := r.git(ctx, env, "add", "--all", "--", "."); err != nil {
		return "", fmt.Errorf("snapshot working tree: %w", err)
	}
	// Removing the paths from the temporary index after the add, instead of
	// excluding them in the add, works whether git ignores them or not.
	if len(exclude) > 0 {
		args := append([]string{"rm", "--cached", "-r", "-q", "--ignore-unmatch", "--"}, exclude...)
		if _, err := r.git(ctx, env, args...); err != nil {
			return "", fmt.Errorf("snapshot working tree: %w", err)
		}
	}
	tree, err := r.git(ctx, env, "write-tree")
	if err != nil {
		return "", fmt.Errorf("snapshot working tree: %w", err)
	}
	return strings.TrimSpace(string(tree)), nil
}

// Changes returns every file that differs between base and head, with renames
// detected and the added and removed lines of each text file.
func (r *Repo) Changes(ctx context.Context, base, head string) ([]Change, error) {
	out, err := r.git(ctx, nil, "diff", "--no-color", "--no-ext-diff", "--no-textconv",
		"--find-renames", "--unified=0", "--src-prefix=a/", "--dst-prefix=b/", base, head, "--")
	if err != nil {
		return nil, fmt.Errorf("diff %s..%s: %w", base, head, err)
	}
	changes, err := parsePatch(out)
	if err != nil {
		return nil, fmt.Errorf("parse diff %s..%s: %w", base, head, err)
	}
	return changes, nil
}

// Tree lists the files of a revision and reads them on demand.
func (r *Repo) Tree(ctx context.Context, rev string) (*Tree, error) {
	out, err := r.git(ctx, nil, "ls-tree", "-r", "-z", "--full-tree", "--name-only", rev)
	if err != nil {
		return nil, fmt.Errorf("list files at %s: %w", rev, err)
	}
	var paths []string
	for p := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	cat, err := r.startCatFile(ctx)
	if err != nil {
		return nil, err
	}
	return &Tree{rev: rev, paths: paths, cat: cat}, nil
}

func (r *Repo) git(ctx context.Context, env []string, args ...string) ([]byte, error) {
	cmd := r.command(ctx, env, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			return nil, fmt.Errorf("git %s: %w", args[0], err)
		}
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, msg)
	}
	return out, nil
}

func (r *Repo) command(ctx context.Context, env []string, args ...string) *exec.Cmd {
	// Settings that change the output format are pinned, so user config such
	// as diff.noprefix or core.quotepath cannot break parsing.
	full := append([]string{
		"-C", r.dir, "-c", "core.quotepath=off", "-c", "diff.noprefix=false",
		"-c", "diff.mnemonicprefix=false", "-c", "diff.relative=false",
	}, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Env = append(os.Environ(), "LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0")
	cmd.Env = append(cmd.Env, env...)
	return cmd
}

// AddWorktree checks rev out into a new detached worktree under a temporary
// directory, for running a tool on the base revision. The returned function
// removes it.
func (r *Repo) AddWorktree(ctx context.Context, rev string) (string, func(), error) {
	parent, err := os.MkdirTemp("", "agent-proof-base-")
	if err != nil {
		return "", nil, fmt.Errorf("worktree for %s: %w", rev, err)
	}
	path := filepath.Join(parent, "tree")
	if _, err := r.git(ctx, nil, "worktree", "add", "--detach", "--quiet", path, rev); err != nil {
		_ = os.RemoveAll(parent)
		return "", nil, fmt.Errorf("worktree for %s: %w", rev, err)
	}
	cleanup := func() {
		_, _ = r.git(context.WithoutCancel(ctx), nil, "worktree", "remove", "--force", path)
		_ = os.RemoveAll(parent)
	}
	return path, cleanup, nil
}
