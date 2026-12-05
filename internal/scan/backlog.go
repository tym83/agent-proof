package scan

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BacklogTitle is the title of the issue that holds a repository's backlog.
const BacklogTitle = "agent-proof backlog"

// maxHistory is the number of runs the backlog keeps for the trend.
const maxHistory = 12

// maxBody keeps the issue body under GitHub's limit of 65536 characters.
const maxBody = 60000

// Point is the size of the backlog at one run.
type Point struct {
	Date  string         `json:"date"`
	Total int            `json:"total"`
	Rules map[string]int `json:"rules"`
}

// State is the machine-readable part of the backlog issue: the totals of the
// last runs, newest last.
type State struct {
	History []Point `json:"history"`
}

// Latest returns the newest point, if any.
func (s State) Latest() (Point, bool) {
	if len(s.History) == 0 {
		return Point{}, false
	}
	return s.History[len(s.History)-1], true
}

const stateMarker = "agent-proof-backlog-state"

var stateBlock = regexp.MustCompile(`<!-- ` + stateMarker + ` (\{.*?\}) -->`)

// ParseState reads the state from a backlog issue body. A body without one
// gives an empty state.
func ParseState(body string) (State, error) {
	m := stateBlock.FindStringSubmatch(body)
	if m == nil {
		return State{}, nil
	}
	var s State
	if err := json.Unmarshal([]byte(m[1]), &s); err != nil {
		return State{}, fmt.Errorf("backlog state: %w", err)
	}
	return s, nil
}

func ruleKey(tool, rule string) string { return tool + " " + rule }

// Backlog renders the issue body for the findings in existing code and
// returns the new state. Findings of one tool and rule are grouped, the
// largest group first, with the change since the previous run.
func Backlog(items []Item, prev State, now time.Time, version string) (string, State) {
	counts := CountByRule(items)
	pt := Point{Date: now.UTC().Format(time.DateOnly), Total: len(items), Rules: map[string]int{}}
	for _, c := range counts {
		pt.Rules[ruleKey(c.Tool, c.Rule)] = c.Count
	}
	st, last := nextState(prev, pt)

	var b strings.Builder
	fmt.Fprintf(&b, "<!-- Written by agent-proof %s on every push to the default branch and weekly; manual edits are overwritten. -->\n", version)
	b.WriteString("This issue is the work queue for findings in existing code. A pull request fixes the findings of one rule, or of one file, " +
		"and the next run updates the counts. Pull requests are judged only on the lines they change, so this debt never blocks them, " +
		"and it does not shrink unless someone works on it.\n\n")
	writeTotals(&b, len(items), len(counts), last)
	writeTrend(&b, st.History)
	writeByRule(&b, counts, pt, last)
	stateLine := stateComment(st)
	writeFindings(&b, items, counts, maxBody-len(stateLine))
	b.WriteString(stateLine)
	return b.String(), st
}

// nextState appends a point to the history; several runs on one day keep
// only the last. It returns the previous point to compare with, nil on the
// first run.
func nextState(prev State, pt Point) (State, *Point) {
	history := append([]Point{}, prev.History...)
	if n := len(history); n > 0 && history[n-1].Date == pt.Date {
		history = history[:n-1]
	}
	var last *Point
	if n := len(history); n > 0 {
		p := history[n-1]
		last = &p
	}
	history = append(history, pt)
	if len(history) > maxHistory {
		history = history[len(history)-maxHistory:]
	}
	return State{History: history}, last
}

func writeTotals(b *strings.Builder, total, rules int, last *Point) {
	if total == 0 {
		b.WriteString("**The backlog is empty.** `agent-proof graduate` switches the repository from advisory to enforce mode.\n\n")
		return
	}
	fmt.Fprintf(b, "**%d findings in %d rules.**", total, rules)
	if last != nil {
		fmt.Fprintf(b, " Previous run (%s): %d, change %s.", last.Date, last.Total, delta(total-last.Total))
	}
	b.WriteString(" When the total reaches `graduation.maxBacklog` in .agent-proof.yaml (0 by default), `agent-proof graduate` switches the repository to enforce mode.\n\n")
}

func writeTrend(b *strings.Builder, history []Point) {
	if len(history) < 2 {
		return
	}
	parts := make([]string, len(history))
	for i, p := range history {
		parts[i] = fmt.Sprintf("%d (%s)", p.Total, p.Date)
	}
	b.WriteString("Trend: " + strings.Join(parts, " → ") + "\n\n")
}

func writeByRule(b *strings.Builder, counts []RuleCount, pt Point, last *Point) {
	if len(counts) == 0 && last == nil {
		return
	}
	b.WriteString("## By rule\n\n| Tool | Rule | Count | Change |\n|---|---|---|---|\n")
	for _, c := range counts {
		fmt.Fprintf(b, "| %s | %s | %d | %s |\n", c.Tool, cell(c.Rule), c.Count, ruleChange(c, last))
	}
	var fixed []string
	var was map[string]int
	if last != nil {
		was = last.Rules
	}
	for key := range was {
		if _, ok := pt.Rules[key]; !ok {
			fixed = append(fixed, key)
		}
	}
	sort.Strings(fixed)
	for _, key := range fixed {
		tool, rule, _ := strings.Cut(key, " ")
		fmt.Fprintf(b, "| %s | %s | 0 | fixed (was %d) |\n", tool, cell(rule), was[key])
	}
	b.WriteString("\n")
}

func ruleChange(c RuleCount, last *Point) string {
	if last == nil {
		return ""
	}
	n, ok := last.Rules[ruleKey(c.Tool, c.Rule)]
	if !ok {
		return "new"
	}
	return delta(c.Count - n)
}

// writeFindings lists the findings per rule in collapsed sections, as many
// rules as fit into budget characters.
func writeFindings(b *strings.Builder, items []Item, counts []RuleCount, budget int) {
	if len(counts) == 0 {
		return
	}
	b.WriteString("## Findings\n\n")
	byRule := map[string][]Item{}
	for _, it := range items {
		k := ruleKey(it.Tool, it.Rule)
		byRule[k] = append(byRule[k], it)
	}
	for i, c := range counts {
		g := ruleSection(c, byRule[ruleKey(c.Tool, c.Rule)])
		if b.Len()+len(g) > budget {
			fmt.Fprintf(b, "The findings of %d more rules do not fit into the issue; run the tools locally (`agent-proof check --local --scope all`) to list them.\n\n", len(counts)-i)
			return
		}
		b.WriteString(g)
	}
}

func ruleSection(c RuleCount, group []Item) string {
	var g strings.Builder
	fmt.Fprintf(&g, "<details><summary>%s %s (%d)</summary>\n\n", c.Tool, c.Rule, c.Count)
	for j, it := range group {
		if j == 100 {
			fmt.Fprintf(&g, "- %d more\n", len(group)-j)
			break
		}
		fmt.Fprintf(&g, "- `%s` %s\n", location(it), strings.ReplaceAll(it.Message, "\n", " "))
	}
	g.WriteString("\n</details>\n\n")
	return g.String()
}

func stateComment(st State) string {
	data, err := json.Marshal(st)
	if err != nil {
		return ""
	}
	return "<!-- " + stateMarker + " " + string(data) + " -->\n"
}

func delta(d int) string {
	switch {
	case d > 0:
		return "+" + strconv.Itoa(d)
	case d < 0:
		return strconv.Itoa(d)
	}
	return "0"
}
