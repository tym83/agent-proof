// Package adopt writes what a repository needs to adopt agent-proof: the
// policy file, the caller workflow and CODEOWNERS entries for gate files, and
// builds the branch ruleset that makes the gate binding.
package adopt

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Options are the inputs of `agent-proof init`.
type Options struct {
	Dir string
	// Approvers are numeric GitHub user IDs.
	Approvers []int64
	// CodeOwner is the @login or @org/team written into CODEOWNERS.
	CodeOwner string
	// Ref is the agent-proof commit the caller workflow pins.
	Ref     string
	Version string
	// Force overwrites existing policy and workflow files.
	Force bool
	// Advisory writes enforcement: advisory into the policy.
	Advisory bool
}

// Result lists what init wrote and what the owner applies by hand.
type Result struct {
	Written   []string
	Skipped   []string
	Languages []string
	Ruleset   string
}

// Files written by init.
const (
	ConfigFile     = ".agent-proof.yaml"
	WorkflowFile   = ".github/workflows/agent-proof.yml"
	BacklogFile    = ".github/workflows/agent-proof-backlog.yml"
	CodeownersFile = ".github/CODEOWNERS"
)

var ownerPattern = regexp.MustCompile(`^@[A-Za-z0-9-]+(/[A-Za-z0-9_.-]+)?$`)

var sha = regexp.MustCompile(`^[0-9a-f]{40}$`)

// Init writes the adoption files into opts.Dir.
func Init(opts Options) (Result, error) {
	switch {
	case len(opts.Approvers) == 0:
		return Result{}, errors.New("at least one approver is required (--approver <numeric GitHub user ID>)")
	case !ownerPattern.MatchString(opts.CodeOwner):
		return Result{}, fmt.Errorf("--codeowner must be @login or @org/team, got %q", opts.CodeOwner)
	case !sha.MatchString(opts.Ref):
		return Result{}, fmt.Errorf("--ref must be the full commit SHA of the agent-proof release to pin, got %q", opts.Ref)
	}
	langs, err := detectLanguages(opts.Dir)
	if err != nil {
		return Result{}, err
	}
	res := Result{Languages: langs}
	// The strict default stays implicit in the written policy.
	enforcement := ""
	if opts.Advisory {
		enforcement = "advisory"
	}
	files := map[string]string{
		ConfigFile:   config(langs, opts.Approvers, verifyCommand(opts.Dir, langs), enforcement),
		WorkflowFile: workflow(opts.Ref, opts.Version, langs),
		BacklogFile:  backlogWorkflow(opts.Ref, opts.Version),
	}
	for _, name := range []string{ConfigFile, WorkflowFile, BacklogFile} {
		full := filepath.Join(opts.Dir, name)
		if _, err := os.Stat(full); err == nil && !opts.Force {
			res.Skipped = append(res.Skipped, name)
			continue
		}
		if err := writeFile(full, files[name]); err != nil {
			return Result{}, err
		}
		res.Written = append(res.Written, name)
	}
	added, err := appendCodeowners(filepath.Join(opts.Dir, CodeownersFile), opts.CodeOwner)
	if err != nil {
		return Result{}, err
	}
	if added {
		res.Written = append(res.Written, CodeownersFile)
	} else {
		res.Skipped = append(res.Skipped, CodeownersFile)
	}
	res.Ruleset = Ruleset()
	return res, nil
}

func detectLanguages(dir string) ([]string, error) {
	var langs []string
	has := func(names ...string) bool {
		for _, n := range names {
			if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
				return true
			}
		}
		return false
	}
	if has("go.mod", "go.work") {
		langs = append(langs, "go")
	}
	if has("package.json", "tsconfig.json") {
		langs = append(langs, "typescript")
	}
	if has("pyproject.toml", "setup.py", "requirements.txt") {
		langs = append(langs, "python")
	}
	shell, err := filepath.Glob(filepath.Join(dir, "*.sh"))
	if err != nil {
		return nil, fmt.Errorf("detect languages: %w", err)
	}
	hack, err := filepath.Glob(filepath.Join(dir, "hack", "*.sh"))
	if err != nil {
		return nil, fmt.Errorf("detect languages: %w", err)
	}
	if len(shell)+len(hack) > 0 {
		langs = append(langs, "shell")
	}
	return langs, nil
}

var makeTest = regexp.MustCompile(`(?m)^test\s*:`)

func verifyCommand(dir string, langs []string) string {
	if data, err := os.ReadFile(filepath.Join(dir, "Makefile")); err == nil && makeTest.Match(data) {
		return "make test"
	}
	switch {
	case slices.Contains(langs, "go"):
		return "go test ./..."
	case slices.Contains(langs, "typescript"):
		return "npm test"
	}
	return ""
}

func config(langs []string, approvers []int64, verify, enforcement string) string {
	var b strings.Builder
	b.WriteString("# agent-proof policy. CI reads it from the base commit of each pull request,\n")
	b.WriteString("# so a change to this file takes effect only after it is merged.\n")
	b.WriteString("apiVersion: agent-proof.dev/v1alpha1\nkind: Project\n")
	if enforcement != "" {
		b.WriteString("enforcement: " + enforcement + " # findings are reported, never fail the verdict\n")
	}
	if len(langs) > 0 {
		b.WriteString("languages: [" + strings.Join(langs, ", ") + "]\n")
	}
	ids := make([]string, len(approvers))
	for i, a := range approvers {
		ids[i] = strconv.FormatInt(a, 10)
	}
	b.WriteString("approvers: [" + strings.Join(ids, ", ") + "] # numeric GitHub user IDs\n")
	if verify != "" {
		b.WriteString("verify:\n  command: " + verify + "\n")
	}
	b.WriteString("limits:\n  prChangedLines: 400\n")
	return b.String()
}

func workflow(ref, version string, langs []string) string {
	golang := slices.Contains(langs, "go")
	var b strings.Builder
	b.WriteString(`# agent-proof gate. This file is a gate file: changing it needs owner approval.
name: agent-proof
on:
  pull_request:
    types: [opened, synchronize, reopened, edited, ready_for_review]
  pull_request_review:
    types: [submitted, dismissed]
permissions: {}
jobs:
`)
	if golang {
		fmt.Fprintf(&b, `  go:
    permissions: {contents: read}
    uses: tym83/agent-proof/.github/workflows/go.yml@%s # v%s
`, ref, version)
	}
	fmt.Fprintf(&b, "  verdict:\n    name: agent-proof\n")
	if golang {
		b.WriteString("    needs: [go]\n    if: ${{ always() }}\n")
	}
	fmt.Fprintf(&b, `    permissions: {contents: read, pull-requests: read, actions: read}
    uses: tym83/agent-proof/.github/workflows/acceptance.yml@%s # v%s
`, ref, version)
	if golang {
		b.WriteString("    with:\n      go-tests: agent-proof-go-tests\n")
	}
	return b.String()
}

func backlogWorkflow(ref, version string) string {
	return fmt.Sprintf(`# agent-proof backlog: keeps the issue "agent-proof backlog" up to date with
# the findings in existing code, weekly and on every push to the default
# branch. Pull requests are judged only on the lines they change; this issue
# is the queue of the remaining debt. This file is a gate file.
name: agent-proof backlog
on:
  schedule:
    - cron: "23 5 * * 1"
  push:
    branches: [main, master]
  workflow_dispatch:
permissions: {}
concurrency:
  group: agent-proof-backlog
  cancel-in-progress: true
jobs:
  backlog:
    permissions: {contents: read, issues: write}
    uses: tym83/agent-proof/.github/workflows/backlog.yml@%s # v%s
`, ref, version)
}

// codeownersPatterns are the CODEOWNERS entries for the built-in gate files.
var codeownersPatterns = []string{
	"/.agent-proof.yaml", "/.agent-proof/", "/.github/", "/.claude/", "/AGENTS.md", "/CLAUDE.md",
	"Makefile", "*.mk", "/lefthook.yml", "/.golangci.yml", "**/testutil/", "**/testing/",
}

const codeownersMarker = "# agent-proof gate files"

func appendCodeowners(path, owner string) (bool, error) {
	existing, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("read %s: %w", path, err)
	}
	if strings.Contains(string(existing), codeownersMarker) {
		return false, nil
	}
	var b strings.Builder
	b.Write(existing)
	if len(existing) > 0 && !strings.HasSuffix(string(existing), "\n") {
		b.WriteString("\n")
	}
	if len(existing) > 0 {
		b.WriteString("\n")
	}
	b.WriteString(codeownersMarker + ": changes need review by the owner\n")
	for _, p := range codeownersPatterns {
		fmt.Fprintf(&b, "%s %s\n", p, owner)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return false, fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil { //nolint:gosec // G306: CODEOWNERS is a tracked repository file
		return false, fmt.Errorf("write %s: %w", path, err)
	}
	return true, nil
}

var advisoryLine = regexp.MustCompile(`(?m)^enforcement:[ \t]*["']?advisory["']?[^\n]*$`)

// Graduate switches the policy in dir from advisory to strict and keeps the
// rest of the file as it is. It returns false, and writes nothing, when the
// policy does not set enforcement: advisory.
func Graduate(dir, note string) (bool, error) {
	path := filepath.Join(dir, ConfigFile)
	data, err := os.ReadFile(path)
	if err != nil {
		return false, fmt.Errorf("read %s: %w", ConfigFile, err)
	}
	if !advisoryLine.Match(data) {
		return false, nil
	}
	line := "enforcement: strict"
	if note != "" {
		line += " # " + note
	}
	out := advisoryLine.ReplaceAllLiteral(data, []byte(line))
	return true, writeFile(path, string(out))
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil { //nolint:gosec // G306: repository files are world-readable
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

const ruleType = "type"

// Ruleset returns the branch ruleset for the default branch as JSON for
// `gh api -X POST repos/OWNER/REPO/rulesets --input -`.
func Ruleset() string {
	rs := map[string]any{
		"name":        "agent-proof",
		"target":      "branch",
		"enforcement": "active",
		"conditions": map[string]any{
			"ref_name": map[string]any{"include": []string{"~DEFAULT_BRANCH"}, "exclude": []string{}},
		},
		"bypass_actors": []any{},
		"rules": []any{
			map[string]any{ruleType: "pull_request", "parameters": map[string]any{
				"required_approving_review_count":   0,
				"dismiss_stale_reviews_on_push":     true,
				"require_code_owner_review":         true,
				"require_last_push_approval":        true,
				"required_review_thread_resolution": false,
			}},
			map[string]any{ruleType: "required_status_checks", "parameters": map[string]any{
				"strict_required_status_checks_policy": false,
				"required_status_checks":               []any{map[string]any{"context": "agent-proof / verdict"}},
			}},
			map[string]any{ruleType: "non_fast_forward"},
			map[string]any{ruleType: "deletion"},
		},
	}
	data, err := json.MarshalIndent(rs, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(data)
}
