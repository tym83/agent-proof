package scan

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// Scope says which findings a change introduced.
type Scope struct {
	// All makes every finding new: the repository wants no debt at all.
	All bool
	// Changed maps a repository path to the lines the change adds. Nil means
	// there is no change to compare with (a push or a scheduled run), so
	// every finding is existing debt.
	Changed map[string]map[int]bool
	// BaseKeys are the keys found by a run of the same tool on the base
	// revision, for ByKey tools. Nil means the base was not scanned; then
	// a ByKey finding is new only under All.
	BaseKeys map[string]bool
}

// Split is the findings of one tool, divided.
type Split struct {
	Tool string `json:"tool"`
	// New findings are on lines the change adds, or absent from the base.
	New []Item `json:"new"`
	// Debt findings were there before the change.
	Debt []Item `json:"debt"`
}

// Partition divides the findings of a tool.
func Partition(t Tool, items []Item, s Scope) Split {
	sp := Split{Tool: t.Name, New: []Item{}, Debt: []Item{}}
	for _, it := range items {
		if isNew(t, it, s) {
			sp.New = append(sp.New, it)
		} else {
			sp.Debt = append(sp.Debt, it)
		}
	}
	return sp
}

func isNew(t Tool, it Item, s Scope) bool {
	switch {
	case s.All:
		return true
	case t.Kind == ByKey:
		return s.BaseKeys != nil && !s.BaseKeys[it.Key]
	case s.Changed == nil:
		return false
	}
	lines, ok := s.Changed[it.File]
	if !ok {
		return false
	}
	// A finding without a line (a whole file) is new when the file changed.
	return it.Line == 0 || lines[it.Line]
}

// Keys returns the set of keys of the findings, for Scope.BaseKeys.
func Keys(items []Item) map[string]bool {
	keys := make(map[string]bool, len(items))
	for _, it := range items {
		keys[it.Key] = true
	}
	return keys
}

// RuleCount is the number of findings of one rule.
type RuleCount struct {
	Tool  string `json:"tool"`
	Rule  string `json:"rule"`
	Count int    `json:"count"`
}

// CountByRule counts findings per tool and rule, largest first.
func CountByRule(items []Item) []RuleCount {
	m := map[[2]string]int{}
	for _, it := range items {
		m[[2]string{it.Tool, it.Rule}]++
	}
	out := make([]RuleCount, 0, len(m))
	for k, n := range m {
		out = append(out, RuleCount{Tool: k[0], Rule: k[1], Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		if out[i].Tool != out[j].Tool {
			return out[i].Tool < out[j].Tool
		}
		return out[i].Rule < out[j].Rule
	})
	return out
}

// maxAnnotations caps the annotations of one run; GitHub shows only the
// first ones of a step anyway.
const maxAnnotations = 50

// WriteGitHub prints the new findings as workflow annotations of the given
// level (error in strict mode, warning in advisory mode) and one notice with
// the size of the existing debt.
func WriteGitHub(w io.Writer, sp Split, level string) {
	for i, it := range sp.New {
		if i == maxAnnotations {
			fmt.Fprintf(w, "::%s title=agent-proof %s::%d more new findings; see the job summary\n", level, sp.Tool, len(sp.New)-i)
			break
		}
		var props []string
		if it.File != "" {
			props = append(props, "file="+escapeProperty(it.File))
			if it.Line > 0 {
				props = append(props, fmt.Sprintf("line=%d", it.Line))
			}
		}
		props = append(props, "title="+escapeProperty(sp.Tool+" "+it.Rule))
		fmt.Fprintf(w, "::%s %s::%s\n", level, strings.Join(props, ","), escapeData(it.Message))
	}
	if n := len(sp.Debt); n > 0 {
		fmt.Fprintf(w, "::notice title=agent-proof %s::%d findings in existing code, not caused by this change; they are tracked in the agent-proof backlog issue\n", sp.Tool, n)
	}
}

// WriteText prints the split for a terminal.
func WriteText(w io.Writer, sp Split) {
	if len(sp.New) == 0 {
		fmt.Fprintf(w, "%s: no new findings", sp.Tool)
	} else {
		fmt.Fprintf(w, "%s: %d new findings", sp.Tool, len(sp.New))
	}
	fmt.Fprintf(w, "; %d in existing code.\n", len(sp.Debt))
	for _, it := range sp.New {
		fmt.Fprintf(w, "  %s %s\n", location(it), it.Rule)
		fmt.Fprintf(w, "    %s\n", it.Message)
	}
}

// Summary renders the job summary of one tool: the new findings first and
// in full, then the existing debt as counts.
func Summary(sp Split, advisory bool) string {
	var b strings.Builder
	switch {
	case len(sp.New) == 0:
		fmt.Fprintf(&b, "### %s: no new findings\n\n", sp.Tool)
	case advisory:
		fmt.Fprintf(&b, "### %s: %d new findings in this change\n\nAdvisory mode: they do not fail the job, but the change introduced them, so fix them in this pull request.\n\n", sp.Tool, len(sp.New))
	default:
		fmt.Fprintf(&b, "### %s: %d new findings in this change\n\nThey fail the job; fix them in this pull request.\n\n", sp.Tool, len(sp.New))
	}
	if len(sp.New) > 0 {
		b.WriteString("| Location | Rule | Message |\n|---|---|---|\n")
		for i, it := range sp.New {
			if i == 200 {
				fmt.Fprintf(&b, "| | | %d more |\n", len(sp.New)-i)
				break
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s |\n", location(it), cell(it.Rule), cell(it.Message))
		}
		b.WriteString("\n")
	}
	if len(sp.Debt) > 0 {
		counts := CountByRule(sp.Debt)
		fmt.Fprintf(&b, "Existing code: %d findings in %d rules, not caused by this change and not blocking. The agent-proof backlog issue tracks them.\n\n", len(sp.Debt), len(counts))
		b.WriteString("| Rule | Count |\n|---|---|\n")
		for i, c := range counts {
			if i == 10 {
				fmt.Fprintf(&b, "| %d more rules | |\n", len(counts)-i)
				break
			}
			fmt.Fprintf(&b, "| %s | %d |\n", cell(c.Rule), c.Count)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func location(it Item) string {
	switch {
	case it.File == "":
		return "(module)"
	case it.Line > 0:
		return fmt.Sprintf("%s:%d", it.File, it.Line)
	}
	return it.File
}

func cell(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.ReplaceAll(s, "|", `\|`)
}

func escapeData(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(s)
}

func escapeProperty(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C").Replace(s)
}
