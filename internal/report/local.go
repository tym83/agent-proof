package report

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Local is the per-worktree state directory, .git/agent-proof. git never
// commits it, so the report and the block counter cannot reach a pull
// request by accident.
type Local struct {
	Dir string
}

// NewLocal returns the state directory inside a git directory.
func NewLocal(gitDir string) Local { return Local{Dir: filepath.Join(gitDir, "agent-proof")} }

// ReportPath is the local acceptance report.
func (l Local) ReportPath() string { return filepath.Join(l.Dir, "report.md") }

// ReadReport returns the local report text; ok is false when there is none.
func (l Local) ReadReport() (string, bool, error) {
	data, err := os.ReadFile(l.ReportPath())
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read local report: %w", err)
	}
	return string(data), true, nil
}

// WriteReport replaces the local report.
func (l Local) WriteReport(text string) error {
	if err := os.MkdirAll(l.Dir, 0o700); err != nil {
		return fmt.Errorf("write local report: %w", err)
	}
	if err := os.WriteFile(l.ReportPath(), []byte(text), 0o600); err != nil {
		return fmt.Errorf("write local report: %w", err)
	}
	return nil
}

// StopBlocksFile is the Stop hook's counter of consecutive blocks, in the
// form "<attempt> <comma-separated finding IDs>". The hook owns its format;
// the CLI only deletes it when a task starts.
const StopBlocksFile = "stop-blocks"

// ResetBlocks deletes the Stop hook's block counter.
func (l Local) ResetBlocks() error {
	if err := os.Remove(filepath.Join(l.Dir, StopBlocksFile)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("reset block counter: %w", err)
	}
	return nil
}

// Start begins a new task: it writes a fresh WIP report built from the brief
// and resets the block counter.
func (l Local) Start(brief Brief) error {
	if err := l.WriteReport(Template(brief)); err != nil {
		return err
	}
	return l.ResetBlocks()
}

// Brief is what the report template takes from templates/brief.md.
type Brief struct {
	Path     string
	ID       string
	Title    string
	Criteria []Criterion
	Plan     []string
}

var (
	briefTitle    = regexp.MustCompile(`^#\s+Brief\s+([^:]+?)\s*:\s*(.+?)\s*$`)
	briefCriteria = regexp.MustCompile(`^\s*(?:[-*]\s*)?\**(R[0-9]+)\**[.:)]\s+(.+?)\s*$`)
	briefStep     = regexp.MustCompile(`^\s*[0-9]+\.\s+(.+?)\s*$`)
)

// ParseBrief reads the task ID and title from the "# Brief <ID>: <outcome>"
// heading, the criteria from "R<n>. ..." lines and the plan from the numbered
// list under "## Plan". Example lines are skipped.
func ParseBrief(path, text string) (Brief, error) {
	b := Brief{Path: path}
	section := ""
	for line := range strings.SplitSeq(text, "\n") {
		if m := briefTitle.FindStringSubmatch(line); m != nil && b.ID == "" {
			b.ID, b.Title = m[1], m[2]
			continue
		}
		if heading, ok := strings.CutPrefix(line, "## "); ok {
			section = strings.TrimSpace(heading)
			continue
		}
		if m := briefCriteria.FindStringSubmatch(line); m != nil && strings.HasPrefix(section, "Acceptance criteria") {
			b.Criteria = append(b.Criteria, Criterion{ID: m[1], Text: m[2], Tests: []string{}})
			continue
		}
		if m := briefStep.FindStringSubmatch(line); m != nil && strings.HasPrefix(section, "Plan") {
			step, _, _ := strings.Cut(m[1], " Check:")
			b.Plan = append(b.Plan, strings.TrimSuffix(strings.TrimSpace(step), "."))
		}
	}
	if b.ID == "" {
		return Brief{}, fmt.Errorf("brief %s: no heading of the form \"# Brief <ID>: <outcome>\"", path)
	}
	return b, nil
}

// Template returns a WIP report for a brief, in the layout of
// templates/acceptance-report.md.
func Template(b Brief) string {
	q := strconv.Quote
	var y strings.Builder
	y.WriteString("version: 1\nstatus: WIP\ntask:\n")
	fmt.Fprintf(&y, "  id: %s\n  title: %s\n", q(b.ID), q(b.Title))
	if b.Path != "" {
		fmt.Fprintf(&y, "  brief: %s\n", q(b.Path))
	}
	y.WriteString("\ncriteria:")
	if len(b.Criteria) == 0 {
		y.WriteString(" []")
	}
	y.WriteString("\n")
	for _, c := range b.Criteria {
		fmt.Fprintf(&y, "  - id: %s\n    text: %s\n    tests: []\n", c.ID, q(c.Text))
	}
	// Plan steps stay comments until the agent reconciles them: a step has
	// no honest status (done, changed, dropped) before work starts.
	y.WriteString("\nplan: []\n")
	for _, p := range b.Plan {
		fmt.Fprintf(&y, "#  - item: %s\n#    status: done\n#    evidence: \"\"\n", q(p))
	}
	y.WriteString("\nremoved: []\nunimplemented: []\ndisputes: []\nquestions: []\ncommands: []\nowner_actions: []\n")
	return Begin + "\n```yaml\n" + y.String() + "```\n" + End + "\n"
}
