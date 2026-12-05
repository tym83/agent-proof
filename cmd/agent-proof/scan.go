package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tym83/agent-proof/internal/engine"
	"github.com/tym83/agent-proof/internal/policy"
	"github.com/tym83/agent-proof/internal/scan"
)

type inputList []string

func (l *inputList) String() string     { return strings.Join(*l, ",") }
func (l *inputList) Set(s string) error { *l = append(*l, s); return nil }

const (
	scopeDiff = "diff"
	scopeAll  = "all"
	modeAuto  = "auto"
)

// toolDir returns the directory a tool ran in relative to the repository
// root, so its relative paths can be made root-relative.
func toolDir(root, dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", dir, err)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return ".", nil //nolint:nilerr // a directory outside the root leaves paths as they are
	}
	return filepath.ToSlash(rel), nil
}

func parseFile(t scan.Tool, file, root, dir string) ([]scan.Item, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, usagef("read %s output: %v", t.Name, err)
	}
	return t.Parse(data, root, dir)
}

// resolveMode turns --mode into strict or advisory.
func resolveMode(flag string, p *policy.Policy) (string, error) {
	switch flag {
	case "", modeAuto:
		return p.Enforcement(), nil
	case policy.Strict, policy.Advisory:
		return flag, nil
	}
	return "", usagef("--mode must be auto, strict or advisory, got %q", flag)
}

func runFindings(ctx context.Context, e env, o *options, args []string) (int, error) {
	if len(args) > 0 {
		return 0, usagef("unexpected arguments %q", args)
	}
	t, ok := scan.Lookup(o.tool)
	if !ok {
		return 0, usagef("--tool must be one of %s, got %q", strings.Join(scan.Names(), ", "), o.tool)
	}
	if o.input == "" {
		return 0, usagef("--input names the tool's JSON output")
	}
	if o.scope != scopeDiff && o.scope != scopeAll {
		return 0, usagef("--scope must be diff or all, got %q", o.scope)
	}
	rng, err := engine.ScanRange(ctx, o.dir, o.base, o.head)
	if err != nil {
		return 0, err
	}
	mode, err := resolveMode(o.mode, rng.Policy)
	if err != nil {
		return 0, err
	}
	if rng.Adoption {
		fmt.Fprintln(e.stderr, "note: "+engine.AdoptionNote(rng.Policy.Enforcement()))
	}
	dir, err := toolDir(rng.Root, o.dir)
	if err != nil {
		return 0, err
	}
	items, err := parseFile(t, o.input, rng.Root, dir)
	if err != nil {
		return 0, err
	}
	scope := scan.Scope{All: o.scope == scopeAll, Changed: rng.Changed}
	if o.baseInput != "" {
		baseItems, err := parseFile(t, o.baseInput, rng.Root, dir)
		if err != nil {
			return 0, err
		}
		scope.BaseKeys = scan.Keys(baseItems)
	} else if t.Kind == scan.ByKey && rng.BaseCommit != "" && !scope.All {
		// Without a base run nothing is known to be new; say so.
		scope.BaseKeys = nil
		if len(items) > 0 {
			fmt.Fprintf(e.stderr, "note: no --base-input, so the %d %s findings count as existing code\n", len(items), t.Name)
		}
	}
	sp := scan.Partition(t, items, scope)
	if err := writeSplit(e, o.output, sp, mode); err != nil {
		return 0, err
	}
	if len(sp.New) > 0 && mode != policy.Advisory {
		return exitFindings, nil
	}
	return exitClean, nil
}

func writeSplit(e env, format string, sp scan.Split, mode string) error {
	advisory := mode == policy.Advisory
	level := "error"
	if advisory {
		level = "warning"
	}
	switch format {
	case formatJSON:
		enc := json.NewEncoder(e.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(sp); err != nil {
			return fmt.Errorf("write findings: %w", err)
		}
	case "github":
		scan.WriteGitHub(e.stdout, sp, level)
		if path := e.getenv("GITHUB_STEP_SUMMARY"); path != "" {
			if err := appendFile(path, scan.Summary(sp, advisory)); err != nil {
				return err
			}
		}
	case "text":
		scan.WriteText(e.stdout, sp)
	default:
		return usagef("unknown output format %q (want text, json or github)", format)
	}
	return nil
}

func appendFile(path, text string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644) //nolint:gosec // G302,G304: the runner names the summary file
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func runBacklog(ctx context.Context, e env, o *options, args []string) (int, error) {
	if len(args) > 0 {
		return 0, usagef("unexpected arguments %q", args)
	}
	if len(o.inputs) == 0 {
		return 0, usagef("give at least one --input <tool>=<file>")
	}
	rng, err := engine.ScanRange(ctx, o.dir, "", "")
	if err != nil {
		return 0, err
	}
	dir, err := toolDir(rng.Root, o.dir)
	if err != nil {
		return 0, err
	}
	var all []scan.Item
	for _, in := range o.inputs {
		name, file, ok := strings.Cut(in, "=")
		t, known := scan.Lookup(name)
		if !ok || !known {
			return 0, usagef("--input must be <tool>=<file> with a tool of %s, got %q", strings.Join(scan.Names(), ", "), in)
		}
		items, err := parseFile(t, file, rng.Root, dir)
		if err != nil {
			return 0, err
		}
		all = append(all, items...)
	}
	var prev scan.State
	if o.previous != "" {
		data, err := os.ReadFile(o.previous)
		if err != nil {
			return 0, usagef("read --previous: %v", err)
		}
		if prev, err = scan.ParseState(string(data)); err != nil {
			fmt.Fprintf(e.stderr, "note: the previous backlog has no readable state (%v); the trend starts over\n", err)
		}
	}
	v, _ := buildVersion()
	body, st := scan.Backlog(all, prev, time.Now(), v)
	if o.output == formatJSON {
		enc := json.NewEncoder(e.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(map[string]any{"items": all, "state": st}); err != nil {
			return 0, fmt.Errorf("write backlog: %w", err)
		}
	} else {
		fmt.Fprint(e.stdout, body)
	}
	fmt.Fprintf(e.stderr, "backlog: %d findings in existing code\n", len(all))
	return exitClean, nil
}
