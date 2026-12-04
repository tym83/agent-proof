// Package actions reads GitHub Actions workflows and composite actions and
// finds what loosens a CI harness: continue-on-error, `|| true` in steps that
// test or lint, --no-verify, and actions or reusable workflows not pinned to
// a commit SHA.
package actions

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"sigs.k8s.io/yaml"
)

// Item kinds.
const (
	KindContinueOnError = "continue-on-error"
	KindOrTrue          = "or-true"
	KindNoVerify        = "no-verify"
	KindUnpinned        = "unpinned"
)

// Item is one harness-loosening construct.
type Item struct {
	Kind string
	// Where names the job and step, for example "jobs.test.steps[2]".
	Where string
	// Code is the offending text, normalised to single spaces.
	Code string
	Line int
}

// IsWorkflow reports whether path is a workflow or a composite action.
func IsWorkflow(p string) bool {
	ext := path.Ext(p)
	if ext != ".yml" && ext != ".yaml" {
		return false
	}
	if strings.HasPrefix(p, ".github/workflows/") {
		return true
	}
	base := path.Base(p)
	return base == "action.yml" || base == "action.yaml"
}

type step struct {
	Name            string `json:"name"`
	Uses            string `json:"uses"`
	Run             string `json:"run"`
	ContinueOnError any    `json:"continue-on-error"`
}

type job struct {
	Uses            string `json:"uses"`
	ContinueOnError any    `json:"continue-on-error"`
	Steps           []step `json:"steps"`
}

type document struct {
	Jobs map[string]job `json:"jobs"`
	Runs struct {
		Steps []step `json:"steps"`
	} `json:"runs"`
}

// Analyze returns the harness-loosening items of a workflow or composite
// action.
func Analyze(src []byte) ([]Item, error) {
	var doc document
	if err := yaml.Unmarshal(src, &doc); err != nil {
		return nil, fmt.Errorf("parse workflow: %w", err)
	}
	var out []Item
	names := make([]string, 0, len(doc.Jobs))
	for n := range doc.Jobs {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		j := doc.Jobs[n]
		where := "jobs." + n
		if truthy(j.ContinueOnError) {
			out = append(out, Item{Kind: KindContinueOnError, Where: where, Code: "continue-on-error: " + fmt.Sprint(j.ContinueOnError)})
		}
		if j.Uses != "" && !pinned(j.Uses) {
			out = append(out, Item{Kind: KindUnpinned, Where: where, Code: "uses: " + j.Uses})
		}
		out = append(out, steps(where, j.Steps)...)
	}
	out = append(out, steps("runs", doc.Runs.Steps)...)
	for i := range out {
		out[i].Line = lineOf(src, out[i])
	}
	return out, nil
}

var testWords = regexp.MustCompile(`(?i)\b(test|tests|testing|check|lint|vet|verify|e2e|make|go|npm|pnpm|yarn|npx|vitest|jest|playwright|pytest|helm|kubeconform|golangci-lint|shellcheck)\b`)

var orTrue = regexp.MustCompile(`\|\|\s*(true|:)\s*($|[;)\n&|])`)

func steps(prefix string, list []step) []Item {
	var out []Item
	for i, s := range list {
		where := fmt.Sprintf("%s.steps[%d]", prefix, i)
		if s.Name != "" {
			where += " (" + s.Name + ")"
		}
		if truthy(s.ContinueOnError) {
			out = append(out, Item{Kind: KindContinueOnError, Where: where, Code: "continue-on-error: " + fmt.Sprint(s.ContinueOnError)})
		}
		if s.Uses != "" && !pinned(s.Uses) {
			out = append(out, Item{Kind: KindUnpinned, Where: where, Code: "uses: " + s.Uses})
		}
		for line := range strings.SplitSeq(s.Run, "\n") {
			code := strings.Join(strings.Fields(line), " ")
			if orTrue.MatchString(line) && (testWords.MatchString(line) || testWords.MatchString(s.Name)) {
				out = append(out, Item{Kind: KindOrTrue, Where: where, Code: code})
			}
			if strings.Contains(line, "--no-verify") {
				out = append(out, Item{Kind: KindNoVerify, Where: where, Code: code})
			}
		}
	}
	return out
}

// truthy treats true, "true" and expressions as set; an expression such as
// ${{ matrix.experimental }} can be true at run time.
func truthy(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		return x != "" && x != "false"
	}
	return false
}

var sha = regexp.MustCompile(`^[0-9a-f]{40}$`)

// pinned reports whether a uses: reference is a local path, a docker image
// by digest, or a repository reference pinned to a full commit SHA.
func pinned(uses string) bool {
	switch {
	case strings.HasPrefix(uses, "./"):
		return true
	case strings.HasPrefix(uses, "docker://"):
		return strings.Contains(uses, "@sha256:")
	}
	_, ref, ok := strings.Cut(uses, "@")
	return ok && sha.MatchString(ref)
}

// lineOf finds the first source line that holds the item's code. sigs.k8s.io
// /yaml does not keep positions, and the constructs are short enough to find
// by text.
func lineOf(src []byte, it Item) int {
	needle := it.Code
	if it.Kind == KindUnpinned {
		needle = strings.TrimPrefix(it.Code, "uses: ")
	}
	if it.Kind == KindContinueOnError {
		needle = "continue-on-error"
	}
	for i, l := range strings.Split(string(src), "\n") {
		if strings.Contains(strings.Join(strings.Fields(l), " "), needle) {
			return i + 1
		}
	}
	return 0
}
