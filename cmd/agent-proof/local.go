package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tym83/agent-proof/internal/check"
	"github.com/tym83/agent-proof/internal/engine"
	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/scan"
)

// localTool is one CI check that `check --local` runs on the working tree.
type localTool struct {
	name string
	// applies reports whether the repository has anything for the tool.
	applies func(root string) bool
	// run runs the tool in dir and returns its JSON output.
	run func(ctx context.Context, dir string) ([]byte, error)
}

func exists(root string, names ...string) bool {
	for _, n := range names {
		if _, err := os.Stat(filepath.Join(root, n)); err == nil {
			return true
		}
	}
	return false
}

// runTool runs a command and returns its stdout. okCodes are the exit codes
// that mean "ran and maybe found something".
func runTool(ctx context.Context, dir string, okCodes []int, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		for _, c := range okCodes {
			if exitErr.ExitCode() == c {
				return stdout.Bytes(), nil
			}
		}
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", name, err, lastLines(stderr.String(), 5))
	}
	return stdout.Bytes(), nil
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// outputFile runs a tool that writes its JSON report to a file.
func outputFile(ctx context.Context, dir string, okCodes []int, name string, args func(path string) []string) ([]byte, error) {
	f, err := os.CreateTemp("", "agent-proof-"+name+"-*.json")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	path := f.Name()
	_ = f.Close()
	defer os.Remove(path)
	if _, err := runTool(ctx, dir, okCodes, name, args(path)...); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return data, nil
}

var localTools = []localTool{
	{
		name:    "golangci-lint",
		applies: func(root string) bool { return exists(root, "go.mod") },
		run: func(ctx context.Context, dir string) ([]byte, error) {
			return outputFile(ctx, dir, nil, "golangci-lint", func(path string) []string {
				return []string{
					"run", "--output.json.path=" + path, "--output.text.path=/dev/null", "--issues-exit-code=0",
					"--max-issues-per-linter=0", "--max-same-issues=0", "./...",
				}
			})
		},
	},
	{
		name:    "govulncheck",
		applies: func(root string) bool { return exists(root, "go.mod") },
		run: func(ctx context.Context, dir string) ([]byte, error) {
			return runTool(ctx, dir, nil, "govulncheck", "-format", "json", "./...")
		},
	},
	{
		name:    "osv-scanner",
		applies: func(string) bool { return true },
		run: func(ctx context.Context, dir string) ([]byte, error) {
			// 1: vulnerabilities found; 128: no lockfiles.
			return runTool(ctx, dir, []int{1, 128}, "osv-scanner", "scan", "source", "--format", "json", "--recursive", ".")
		},
	},
	{
		name:    "zizmor",
		applies: func(root string) bool { return exists(root, ".github/workflows") },
		run: func(ctx context.Context, dir string) ([]byte, error) {
			// zizmor exits 10 and up when it finds something.
			return runTool(ctx, dir, []int{10, 11, 12, 13, 14}, "zizmor", "--format", "json", "--offline", "--no-progress", ".")
		},
	},
	{
		name:    "gitleaks",
		applies: func(string) bool { return true },
		run: func(ctx context.Context, dir string) ([]byte, error) {
			return outputFile(ctx, dir, []int{1}, "gitleaks", func(path string) []string {
				return []string{"dir", "--no-banner", "--redact", "--report-format", "json", "--report-path", path, "."}
			})
		},
	},
}

func runCheck(ctx context.Context, e env, o *options, args []string) (int, error) {
	if len(args) > 0 {
		return 0, usagef("unexpected arguments %q", args)
	}
	if !o.local {
		return 0, usagef("check runs with --local; in CI the reusable workflows run the same checks")
	}
	if o.scope != scopeDiff && o.scope != scopeAll {
		return 0, usagef("--scope must be diff or all, got %q", o.scope)
	}
	selected, err := selectTools(o.tools)
	if err != nil {
		return 0, err
	}
	rng, err := engine.ScanWorktree(ctx, o.dir, o.base)
	if err != nil {
		return 0, err
	}
	// The tools run in the directory given with -C, so a module below the
	// repository root is checked like the workflows' working-directory.
	sub, err := subdir(rng.Root, o.dir)
	if err != nil {
		return 0, err
	}
	fmt.Fprintf(e.stdout, "Checking the working tree against %s (enforcement %s).\n", short(rng.BaseCommit), rng.Policy.Enforcement())
	failed, skipped := 0, []string{}
	for _, lt := range selected {
		if !lt.applies(filepath.Join(rng.Root, sub)) {
			continue
		}
		if _, err := exec.LookPath(lt.name); err != nil {
			skipped = append(skipped, lt.name)
			continue
		}
		n, err := localScan(ctx, e, rng, sub, lt, o.scope)
		if err != nil {
			fmt.Fprintf(e.stdout, "%s: could not run: %v\n", lt.name, err)
			failed++
			continue
		}
		failed += n
	}
	if exists(filepath.Join(rng.Root, sub), "go.mod") && !o.skipTests {
		n, err := localGate(ctx, e, o, rng, sub)
		if err != nil {
			return 0, err
		}
		failed += n
	}
	if len(skipped) > 0 {
		fmt.Fprintf(e.stdout, "Not installed, so not checked: %s. The pod manifest in hack/local-check-pod.yaml has them all.\n", strings.Join(skipped, ", "))
	}
	if failed > 0 {
		fmt.Fprintf(e.stdout, "%d problems on the lines you changed: fix them before you push, in advisory and in strict mode alike.\n", failed)
		return exitFindings, nil
	}
	fmt.Fprintln(e.stdout, "No new findings on the lines you changed.")
	return exitClean, nil
}

// subdir returns dir relative to the repository root, "." for the root.
func subdir(root, dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("-C %s: %w", dir, err)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", usagef("-C %s is outside the repository %s", dir, root)
	}
	return filepath.ToSlash(rel), nil
}

// selectTools returns the tools named in a comma-separated list, or all of
// them for an empty list.
func selectTools(list string) ([]localTool, error) {
	if list == "" {
		return localTools, nil
	}
	var out []localTool
	names := make([]string, len(localTools))
	for i, lt := range localTools {
		names[i] = lt.name
	}
	for name := range strings.SplitSeq(list, ",") {
		i := slices.Index(names, strings.TrimSpace(name))
		if i < 0 {
			return nil, usagef("--tools takes %s, got %q", strings.Join(names, ", "), name)
		}
		out = append(out, localTools[i])
	}
	return out, nil
}

// localScan runs one tool, on the base too for tools that match findings by
// key, and prints the split. It returns the number of new findings.
func localScan(ctx context.Context, e env, rng *engine.Range, sub string, lt localTool, scopeFlag string) (int, error) {
	t, _ := scan.Lookup(lt.name)
	out, err := lt.run(ctx, filepath.Join(rng.Root, sub))
	if err != nil {
		return 0, err
	}
	items, err := t.Parse(out, rng.Root, sub)
	if err != nil {
		return 0, err
	}
	scope := scan.Scope{All: scopeFlag == scopeAll, Changed: rng.Changed}
	if t.Kind == scan.ByKey && len(items) > 0 && rng.BaseCommit != "" && !scope.All {
		baseItems, err := localBaseScan(ctx, rng, sub, lt, t)
		switch {
		case errors.Is(err, errNoWorktree):
			return 0, err
		case err != nil:
			// As in CI: without a base run the findings count as existing code.
			fmt.Fprintf(e.stdout, "%s: the run on the base failed, so its findings count as existing code: %v\n", lt.name, err)
		default:
			scope.BaseKeys = scan.Keys(baseItems)
		}
	}
	sp := scan.Partition(t, items, scope)
	scan.WriteText(e.stdout, sp)
	return len(sp.New), nil
}

// errNoWorktree marks a failure to create the base worktree, which stops
// the check; a failing tool run on the base only loses the comparison.
var errNoWorktree = errors.New("base worktree")

// localBaseScan runs one tool on a worktree of the base commit and parses its
// findings.
func localBaseScan(ctx context.Context, rng *engine.Range, sub string, lt localTool, t scan.Tool) ([]scan.Item, error) {
	tree, cleanup, err := engine.BaseWorktree(ctx, rng.Root, rng.BaseCommit)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errNoWorktree, err)
	}
	defer cleanup()
	out, err := lt.run(ctx, filepath.Join(tree, sub))
	if err != nil {
		return nil, err
	}
	return t.Parse(out, tree, sub)
}

// localGate runs the tests as the CI test job does and judges the working
// tree with the verdict's code and test rules.
func localGate(ctx context.Context, e env, o *options, rng *engine.Range, sub string) (int, error) {
	f, err := os.CreateTemp("", "agent-proof-head-*.json")
	if err != nil {
		return 0, fmt.Errorf("tests: %w", err)
	}
	defer os.Remove(f.Name())
	cmd := exec.CommandContext(ctx, "go", "test", "-json", "-shuffle=on", "./...")
	cmd.Dir, cmd.Stdout = filepath.Join(rng.Root, sub), f
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	runErr := cmd.Run()
	_ = f.Close()
	if _, isExit := errors.AsType[*exec.ExitError](runErr); runErr != nil && !isExit {
		return 0, fmt.Errorf("go test: %w", runErr)
	}
	o.output = string(finding.Text)
	opts, err := engineOptions(e, o, "check", check.Families)
	if err != nil {
		return 0, err
	}
	opts.Dir, opts.Base, opts.Worktree = rng.Root, rng.BaseCommit, true
	opts.TestJSON, opts.NoReport, opts.LocalReport, opts.GitHub = []string{f.Name()}, true, false, nil
	out, err := engine.Run(ctx, opts)
	if err != nil {
		return 0, err
	}
	if err := finding.Write(e.stdout, finding.Text, out.Result); err != nil {
		return 0, err
	}
	// Findings only the owner can clear (gate files, policy) are not the
	// agent's to fix; they go into the report under needsApproval.
	n := 0
	for _, f := range engine.GateView(out).Findings {
		if f.OwnerOnly {
			fmt.Fprintf(e.stdout, "%s %s needs the owner's approval: list it under needsApproval in the report.\n", f.Rule, f.ID)
			continue
		}
		n++
	}
	return n, nil
}
