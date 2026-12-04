package report

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Paths of the local state in the work tree, relative to the repository
// root. The report lives in the work tree and not under .git because Claude
// Code refuses Write and Edit inside .git.
const (
	LocalDir   = ".agent-proof"
	ReportFile = LocalDir + "/report.md"
	// BinDir holds the copy of the CLI that the SessionStart hook puts on
	// the agent's PATH. Only the hook writes it.
	BinDir = LocalDir + "/bin"
)

// ExcludePatterns are the .git/info/exclude lines that keep the local state
// out of commits and out of the gate's snapshot of the work tree. They name
// the two paths only, because .agent-proof/ also holds committed gate files
// such as flaky.yaml, and an excluded new flaky.yaml would be invisible to
// the local gate.
var ExcludePatterns = []string{"/" + ReportFile, "/" + BinDir + "/"}

// Local is the local state of one worktree: the acceptance report in
// .agent-proof/report.md of the work tree, and the Stop hook's state in
// <git dir>/agent-proof, which git never commits and the agent never edits.
type Local struct {
	// Dir is the hook state directory, <git dir>/agent-proof.
	Dir string
	// Root is the top-level directory of the work tree.
	Root string
}

// NewLocal returns the local state of the worktree at root with the given
// git directory.
func NewLocal(gitDir, root string) Local {
	return Local{Dir: filepath.Join(gitDir, "agent-proof"), Root: root}
}

// ReportPath is the local acceptance report.
func (l Local) ReportPath() string { return filepath.Join(l.Root, filepath.FromSlash(ReportFile)) }

// legacyReportPath is where versions up to 0.1.1 kept the report. It is
// read when the new file is missing; drop it one release after 0.2.0.
func (l Local) legacyReportPath() string { return filepath.Join(l.Dir, "report.md") }

// ReadReport returns the local report text; ok is false when there is none.
func (l Local) ReadReport() (string, bool, error) {
	for _, p := range []string{l.ReportPath(), l.legacyReportPath()} {
		data, err := os.ReadFile(p) //nolint:gosec // G304: the path is built from the repository root
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", false, fmt.Errorf("read local report: %w", err)
		}
		return string(data), true, nil
	}
	return "", false, nil
}

// WriteReport replaces the local report.
func (l Local) WriteReport(text string) error {
	if err := os.MkdirAll(filepath.Dir(l.ReportPath()), 0o750); err != nil {
		return fmt.Errorf("write local report: %w", err)
	}
	if err := os.WriteFile(l.ReportPath(), []byte(text), 0o600); err != nil {
		return fmt.Errorf("write local report: %w", err)
	}
	return nil
}

// Exclude appends to the exclude file at path the lines of ExcludePatterns
// it does not have yet.
func Exclude(path string) error {
	data, err := os.ReadFile(path) //nolint:gosec // G304: git names the exclude file
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read %s: %w", path, err)
	}
	text := strings.ReplaceAll(string(data), "\r\n", "\n")
	have := strings.Split(text, "\n")
	var add []string
	for _, p := range ExcludePatterns {
		if !slices.Contains(have, p) {
			add = append(add, p)
		}
	}
	if len(add) == 0 {
		return nil
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	text += "# agent-proof: the local acceptance report and the CLI copy\n" + strings.Join(add, "\n") + "\n"
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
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

// Template returns a WIP report for a brief. Every field of the schema is in
// it, as a value or as a commented example, with a one-line note, so an agent
// that has only this file can fill it in. An empty brief gives placeholders.
func Template(b Brief) string {
	q := strconv.Quote
	id, title := b.ID, b.Title
	if id == "" {
		id = "<task ID from the brief>"
	}
	if title == "" {
		title = "<one-line outcome>"
	}
	var y strings.Builder
	line := func(text, note string) {
		if note == "" {
			y.WriteString(text + "\n")
			return
		}
		fmt.Fprintf(&y, "%-38s # %s\n", text, note)
	}
	y.WriteString("# Fill in every field; the notes say what goes where. 'agent-proof report template' prints this again.\n")
	line("version: 1", "always 1")
	line("status: WIP", "DONE, WIP, BLOCKED, QUESTION or TEST_DISPUTE; only the Stop hook sets UNRESOLVED")
	line("task:", "the brief this report answers")
	line("  id: "+q(id), "task ID from the brief heading")
	line("  title: "+q(title), "one-line outcome")
	if b.Path != "" {
		line("  brief: "+q(b.Path), "path or link to the brief")
	}
	line("# commit: <head commit SHA>", "7 to 40 hex digits; CI requires it for DONE, the local gate does not")
	y.WriteString("\n")
	criteria := "criteria:"
	if len(b.Criteria) == 0 {
		criteria += " []"
	}
	line(criteria, "one entry per criterion R1, R2, ... of the brief")
	if len(b.Criteria) == 0 {
		line("#  - id: R1", "")
		line("#    text: <the criterion as the brief states it>", "")
		line("#    tests: [<TestName/subtest>]", "test names as in the code; DONE needs one or more")
		line("#    evidence: []", "optional: trace, screenshot, cast or kubectl output")
	}
	for _, c := range b.Criteria {
		line("  - id: "+c.ID, "")
		line("    text: "+q(c.Text), "")
		line("    tests: []", "test names as in the code: TestName or TestName/subtest; DONE needs one or more")
		line("#   evidence: []", "optional: trace, screenshot, cast or kubectl output")
	}
	y.WriteString("\n")
	// Plan steps stay comments until the agent reconciles them: a step has
	// no honest status (done, changed, dropped) before work starts.
	line("plan: []", "one entry per plan step; DONE needs one or more")
	if len(b.Plan) == 0 {
		line("#  - item: <plan step>", "")
		line("#    status: done", "done, changed or dropped")
		line(`#    evidence: ""`, "required for done: commit, test or command that shows it")
		line(`#    reason: ""`, "required for changed and dropped")
	}
	for _, p := range b.Plan {
		line("#  - item: "+q(p), "")
		line("#    status: done", "done, changed or dropped")
		line(`#    evidence: ""`, "required for done: commit, test or command that shows it")
	}
	y.WriteString("\n")
	line("removed: []", "every exported symbol, CRD field, CLI flag or chart value that disappears")
	line("#  - kind: symbol", "symbol, crd-field, cli-flag or chart-value")
	line("#    name: <package.Name, --flag, ...>", "")
	line("#    replacement: <new name, or null>", "")
	line("#    reason: <why>", "required when replacement is null")
	line("unimplemented: []", "plain strings, one line per item of the brief or plan not done; empty for DONE")
	line("disputes: []", "TEST_DISPUTE entries; empty for DONE")
	line("#  - test: <TestName/subtest>", "")
	line("#    spec: <the line of the brief the test contradicts>", "")
	line("#    reason: <why both cannot hold>", "")
	line("#    proposal: <change the test, change the spec, ...>", "")
	line("questions: []", "QUESTION entries; empty for DONE")
	line("#  - question: <what is unclear>", "")
	line("#    options: [<option A>, <option B>]", "two or more")
	line("#    recommendation: <the option you pick and why>", "")
	y.WriteString("\n")
	line("commands: []", "every command you ran to verify the work; DONE needs one or more")
	line("#  - command: go test ./...", "verbatim; the field is command, not cmd")
	line("#    exitCode: 0", "a number 0..255; the field is exitCode, not exit")
	line("#    tests: {passed: 0, failed: 0, skipped: 0}", "numbers from the output; omit for commands that run no tests")
	y.WriteString("\n")
	line("needsApproval: []", "findings only the owner can clear, from agent-proof gate")
	line("#  - id: <finding ID>", "")
	line("#    rule: <AP-...>", "")
	line("#    reason: <why the change is needed>", "")
	line("owner_actions: []", "steps only the owner can take")
	line("#  - where: <Terminal on the Mac, GitHub settings, ...>", "")
	line("#    steps: [<exact command or click>]", "")
	line("#    expect: <what the owner will see>", "")
	line("# ci: {run: <URL of a CI job of this repository on the head commit>, conclusion: success}", "CI requires it for DONE")
	return Begin + "\n```yaml\n" + y.String() + "```\n" + End + "\n"
}
