package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGateNeverSkipsReport guards the --no-report flag: it exists for pilots
// over history, so no workflow this repository ships and no file of the
// Claude Code plugin may pass it to the CLI. The engine also refuses it with
// --pr, which acceptance.yml always passes; this test catches a workflow
// edit before it reaches that refusal.
func TestGateNeverSkipsReport(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..")
	var files []string
	for _, dir := range []string{".github/workflows", "plugin"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if !containsSuffix(files, filepath.Join(".github", "workflows", "acceptance.yml")) {
		t.Fatalf("acceptance.yml not found among %d files; the guard checks nothing", len(files))
	}
	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "-no-report") {
			t.Errorf("%s passes --no-report; the flag is for history pilots and must never reach the gate", path)
		}
	}
	got := workflowOfInit(t)
	if strings.Contains(got, "no-report") {
		t.Errorf("the workflow written by init passes --no-report:\n%s", got)
	}
}

func containsSuffix(paths []string, suffix string) bool {
	for _, p := range paths {
		if strings.HasSuffix(p, suffix) {
			return true
		}
	}
	return false
}

// workflowOfInit runs init in an empty repository and returns the caller
// workflow it writes.
func workflowOfInit(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.26\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	code := run(t.Context(), []string{"init", "-C", dir, "--approver", "1", "--codeowner", "@o", "--ref", "0123456789abcdef0123456789abcdef01234567"},
		env{stdout: &out, stderr: &out, getenv: func(string) string { return "" }})
	if code != exitClean {
		t.Fatalf("init: exit %d\n%s", code, out.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, ".github", "workflows", "agent-proof.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
