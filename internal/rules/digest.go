package rules

import (
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Section is one principle document.
type Section struct {
	Number int
	Title  string
	// File is the document under principles/ in the agent-proof repository.
	File string
}

// Sections are the nine principle documents.
var Sections = []Section{
	{1, "Design and architecture", "01-design.md"},
	{2, "Code", "02-code.md"},
	{3, "User experience", "03-ux.md"},
	{4, "Tests", "04-tests.md"},
	{5, "Scenarios on live clusters", "05-live-clusters.md"},
	{6, "Security", "06-security.md"},
	{7, "Load and benchmarks", "07-load-and-benchmarks.md"},
	{8, "Acceptance of agent work", "08-acceptance.md"},
	{9, "Visual design", "09-visual-design.md"},
}

// Task describes a task for choosing the principles that apply to it.
type Task struct {
	// Languages of the repository, from its policy.
	Languages []string
	// Paths the task names or touches.
	Paths []string
	// Text is the brief, if any.
	Text string
}

var (
	webExt     = []string{".ts", ".tsx", ".js", ".jsx", ".mjs", ".css", ".scss", ".html", ".vue", ".svelte", ".astro"}
	codeLangs  = []string{"go", "typescript", "python", "shell"}
	uiWords    = regexp.MustCompile(`(?i)\b(ui|ux|site|page|screen|button|form|layout|css|frontend|landing|dashboard)\b`)
	secWords   = regexp.MustCompile(`(?i)\b(security|auth\w*|secret|token|password|credential|crypto\w*|permission|rbac|tls|cve|vulnerab\w*)\b`)
	k8sWords   = regexp.MustCompile(`(?i)\b(cluster|kubernetes|k8s|helm|chart|operator|controller|crd|kubectl|pod)s?\b`)
	designWord = regexp.MustCompile(`(?i)\b(design doc|architecture|adr|rfc|api design|migration)\b`)
	loadWords  = regexp.MustCompile(`(?i)\b(benchmark|performance|latency|throughput|load test|perf)\w*\b`)
	pathToken  = regexp.MustCompile(`[A-Za-z0-9_./-]+\.(go|ts|tsx|js|jsx|mjs|css|scss|html|vue|svelte|sh|py|ya?ml|md|tpl|json)\b|[A-Za-z0-9_.-]+/[A-Za-z0-9_./-]*`)
)

// PathsIn returns the file and directory paths a brief mentions.
func PathsIn(text string) []string {
	var out []string
	for _, m := range pathToken.FindAllString(text, -1) {
		m = strings.Trim(m, "./")
		if m == "" || strings.Contains(m, "://") || strings.HasPrefix(m, "http") {
			continue
		}
		if !slices.Contains(out, m) {
			out = append(out, m)
		}
	}
	return out
}

// Relevant returns the numbers of the principle sections that apply to a
// task. Code, tests and acceptance always apply.
func Relevant(t Task) []int {
	set := map[int]bool{2: true, 4: true, 8: true}
	langs := slices.Clone(t.Languages)
	for _, p := range t.Paths {
		ext := path.Ext(p)
		switch {
		case ext == ".go":
			langs = append(langs, "go")
		case ext == ".sh":
			langs = append(langs, "shell")
		case ext == ".py":
			langs = append(langs, "python")
		case slices.Contains(webExt, ext):
			langs = append(langs, "web")
		}
		switch {
		case strings.HasPrefix(p, ".github/"):
			set[6] = true
		case strings.Contains(p, "charts/") || path.Base(p) == "Chart.yaml" || strings.HasPrefix(p, "deploy/") || strings.HasPrefix(p, "manifests/"):
			set[5] = true
		case strings.HasPrefix(p, "docs/design") || strings.HasPrefix(p, "docs/adr"):
			set[1] = true
		}
	}
	for _, l := range langs {
		if slices.Contains(codeLangs, l) {
			set[6] = true
		}
		if l == "typescript" || l == "web" {
			set[3], set[9] = true, true
		}
	}
	if uiWords.MatchString(t.Text) {
		set[3], set[9] = true, true
	}
	if secWords.MatchString(t.Text) {
		set[6] = true
	}
	if k8sWords.MatchString(t.Text) {
		set[5] = true
	}
	if designWord.MatchString(t.Text) {
		set[1] = true
	}
	if loadWords.MatchString(t.Text) {
		set[7] = true
	}
	out := make([]int, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}

// Enforced reports whether CI or a hook decides the rule mechanically.
func (r Rule) Enforced() bool {
	return r.Status == "measured" && (r.Layer == "ci" || r.Layer == "hook")
}

// InSections returns the rules of the given sections, the ones CI and the
// hooks enforce first, each group in registry order.
func (r *Registry) InSections(sections []int) []Rule {
	var enforced, judged []Rule
	for _, rule := range r.Rules {
		if !slices.Contains(sections, rule.Section) {
			continue
		}
		if rule.Enforced() {
			enforced = append(enforced, rule)
		} else {
			judged = append(judged, rule)
		}
	}
	return append(enforced, judged...)
}
