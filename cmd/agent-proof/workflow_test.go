package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"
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

// workflowSteps returns the run scripts of a workflow by step name.
func workflowSteps(t *testing.T, path string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var wf struct {
		Jobs map[string]struct {
			Steps []struct {
				Name string `json:"name"`
				Run  string `json:"run"`
			} `json:"steps"`
		} `json:"jobs"`
	}
	if err := yaml.Unmarshal(data, &wf); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	steps := map[string]string{}
	for _, job := range wf.Jobs {
		for _, s := range job.Steps {
			if s.Run != "" {
				steps[s.Name] = s.Run
			}
		}
	}
	return steps
}

// TestStepsThatReadExitCodesTurnErrexitOff: the runner starts every script
// with bash -e, so a step that runs a command and then reads $? ends at the
// command, before it can turn a finding into a warning.
func TestStepsThatReadExitCodesTurnErrexitOff(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob(filepath.Join("..", "..", ".github", "workflows", "*.yml"))
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, path := range files {
		for name, script := range workflowSteps(t, path) {
			read := strings.Index(script, "$?")
			if read < 0 || strings.Contains(script, "|| rc=$?") {
				continue
			}
			checked++
			if off := strings.Index(script, "set +e"); off < 0 || off > read {
				t.Errorf("%s: step %q reads $? under set -e", filepath.Base(path), name)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no step reads $?; the guard checks nothing")
	}
}

// TestGitleaksStepInAdvisoryMode runs the step as the runner does, with a
// gitleaks that finds a secret.
func TestGitleaksStepInAdvisoryMode(t *testing.T) {
	t.Parallel()
	script := workflowSteps(t, filepath.Join("..", "..", ".github", "workflows", "security.yml"))["Scan for secrets"]
	if script == "" {
		t.Fatal("security.yml has no step \"Scan for secrets\"")
	}
	for _, tc := range []struct {
		advisory string
		found    string
		wantErr  bool
		want     string
	}{
		{advisory: "true", found: "1", want: "::warning title=agent-proof gitleaks::"},
		{advisory: "true", found: "0"},
		{advisory: "true", found: "2", wantErr: true},
		{advisory: "false", found: "1", wantErr: true},
	} {
		t.Run("advisory="+tc.advisory+",exit="+tc.found, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			bin := filepath.Join(dir, "bin")
			if err := os.Mkdir(bin, 0o700); err != nil {
				t.Fatal(err)
			}
			for name, body := range map[string]string{
				"go":       "#!/bin/sh\n[ \"$1\" = env ] && echo \"" + dir + "\"\nexit 0\n",
				"gitleaks": "#!/bin/sh\nexit " + tc.found + "\n",
			} {
				if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o700); err != nil { //nolint:gosec // the fakes must be executable
					t.Fatal(err)
				}
			}
			cmd := exec.CommandContext(t.Context(), "bash", "-e", "-c", script) //nolint:gosec // the script is the repository's own workflow
			cmd.Env = []string{"PATH=" + bin + ":" + os.Getenv("PATH"), "ADVISORY=" + tc.advisory, "BASE_SHA=", "HEAD_SHA=",
				"GITHUB_STEP_SUMMARY=" + filepath.Join(dir, "summary.md")}
			out, err := cmd.CombinedOutput()
			if (err != nil) != tc.wantErr || !strings.Contains(string(out), tc.want) {
				t.Errorf("err %v, output:\n%s", err, out)
			}
		})
	}
}
