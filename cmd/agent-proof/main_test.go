package main

import (
	"bytes"
	"context"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rogpeppe/go-internal/testscript"
)

var update = flag.Bool("update", false, "rewrite golden files")

func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){
		"agent-proof": func() {
			os.Exit(run(context.Background(), os.Args[1:], env{stdout: os.Stdout, stderr: os.Stderr, getenv: os.Getenv}))
		},
	})
}

// TestScripts runs the built binary through the scenarios in
// testdata/script.
func TestScripts(t *testing.T) {
	t.Parallel()
	testscript.Run(t, testscript.Params{
		Dir: "testdata/script",
		Setup: func(e *testscript.Env) error {
			e.Vars = append(e.Vars,
				"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
				"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
				"GIT_AUTHOR_DATE=2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z",
				"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
				"GH_TOKEN=", "GITHUB_TOKEN=", "GITHUB_REPOSITORY=",
			)
			return nil
		},
	})
}

// TestHelp compares the help of every command with its golden file.
func TestHelp(t *testing.T) {
	t.Parallel()
	cases := map[string][]string{"agent-proof": {"--help"}}
	for _, c := range commands() {
		cases[strings.ReplaceAll(c.name, " ", "-")] = append(strings.Fields(c.name), "--help")
	}
	for name, args := range cases {
		var stdout, stderr bytes.Buffer
		code := run(t.Context(), args, env{stdout: &stdout, stderr: &stderr, getenv: func(string) string { return "" }})
		if code != exitClean || stderr.Len() > 0 {
			t.Errorf("%s: exit %d, stderr %q", strings.Join(args, " "), code, stderr.String())
		}
		golden(t, filepath.Join("testdata", "help", name+".golden"), stdout.String())
	}
}

func golden(t *testing.T, path, got string) {
	t.Helper()
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run go test -update to create it)", err)
	}
	if got != string(want) {
		t.Errorf("%s differs from the output:\n--- want\n%s\n--- got\n%s", path, want, got)
	}
}

// TestExitCodes checks the exit code contract without a repository.
func TestExitCodes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	tests := []struct {
		args []string
		want int
	}{
		{nil, exitUsage},
		{[]string{"frobnicate"}, exitUsage},
		{[]string{"verdict", "--bogus"}, exitUsage},
		{[]string{"verdict", "-o", "xml", "-C", dir}, exitUsage},
		{[]string{"explain"}, exitUsage},
		{[]string{"explain", "AP-NOPE-001"}, exitUsage},
		{[]string{"explain", "ap-test-002"}, exitClean},
		{[]string{"version"}, exitClean},
		{[]string{"verdict", "-C", dir}, exitInfra},
		{[]string{"report", "set-status", "MAYBE", "-C", dir}, exitUsage},
	}
	for _, tc := range tests {
		var stdout, stderr bytes.Buffer
		if got := run(t.Context(), tc.args, env{stdout: &stdout, stderr: &stderr, getenv: func(string) string { return "" }}); got != tc.want {
			t.Errorf("agent-proof %s: exit %d, want %d\nstderr: %s", strings.Join(tc.args, " "), got, tc.want, stderr.String())
		}
	}
}
