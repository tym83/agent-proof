// Package gittest builds small git repositories for tests: write files,
// commit, and get the commit names back. It lives under internal/diff because
// diff is the only package allowed to run git.
package gittest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Repo is a temporary git repository owned by one test.
type Repo struct {
	tb  testing.TB
	Dir string
}

// New creates an empty repository with branch main in a temporary directory.
func New(tb testing.TB) *Repo {
	tb.Helper()
	r := &Repo{tb: tb, Dir: tb.TempDir()}
	r.Git("init", "--quiet", "--initial-branch=main")
	return r
}

// Git runs git in the repository and returns its trimmed standard output.
// Any failure ends the test.
func (r *Repo) Git(args ...string) string {
	r.tb.Helper()
	cmd := exec.CommandContext(r.tb.Context(), "git", append([]string{"-C", r.Dir}, args...)...) //nolint:gosec // G204: tests pass fixed git arguments
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_AUTHOR_DATE=2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.tb.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

// Write creates or replaces files; the map goes from slash-separated path to
// contents. A file whose contents are the empty string is removed instead.
func (r *Repo) Write(files map[string]string) {
	r.tb.Helper()
	for p, content := range files {
		full := filepath.Join(r.Dir, filepath.FromSlash(p))
		if content == "" {
			if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
				r.tb.Fatalf("remove %s: %v", p, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			r.tb.Fatalf("create directory for %s: %v", p, err)
		}
		if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
			r.tb.Fatalf("write %s: %v", p, err)
		}
	}
}

// Commit stages everything and commits it, returning the commit name.
func (r *Repo) Commit(msg string) string {
	r.tb.Helper()
	r.Git("add", "--all")
	r.Git("commit", "--quiet", "--allow-empty", "-m", msg)
	return r.Git("rev-parse", "HEAD")
}

// CommitFiles writes files and commits them in one step.
func (r *Repo) CommitFiles(msg string, files map[string]string) string {
	r.tb.Helper()
	r.Write(files)
	return r.Commit(msg)
}
