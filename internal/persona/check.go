package persona

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tym83/agent-proof/internal/schema"
)

// Rule IDs that persona check reports.
const (
	RuleReport  = "U-15" // a report that breaks the schema or contradicts its own steps
	RuleConfirm = "U-16" // a finding reproduced in enough runs or backed by a site check
)

// MinRuns is how many runs of one persona must show a finding before it
// counts (U-16).
const MinRuns = 3

// ReportFile is the name of a report file; every file with this name under
// the directory is checked.
const ReportFile = "report.json"

// Options of Check.
type Options struct {
	// WebResult is the path of a web-result.json from the site check; check
	// evidence counts only when it names a test that failed there.
	WebResult string
	// Personas is a directory of persona briefs (<id>.yaml); when set, each
	// report's limits must match its persona.
	Personas string
}

// Rejected is a report that failed validation; its findings are not counted.
type Rejected struct {
	Path     string   `json:"path"`
	Rule     string   `json:"rule"`
	Problems []string `json:"problems"`
}

// Group is one finding as seen across runs of one persona.
type Group struct {
	Key       string   `json:"key"`
	Persona   string   `json:"persona"`
	Title     string   `json:"title"`
	Severity  string   `json:"severity"`
	Category  string   `json:"category"`
	URL       string   `json:"url"`
	Target    string   `json:"target"`
	Expected  string   `json:"expected"`
	Runs      []string `json:"runs"`
	Reports   []string `json:"reports"`
	Checks    []string `json:"checks,omitempty"`
	Confirmed bool     `json:"confirmed"`
	// Why says what confirmed the finding, or what it still lacks.
	Why          string   `json:"why"`
	Reproduction []string `json:"reproduction,omitempty"`
}

// Result is the outcome of Check.
type Result struct {
	Dir      string     `json:"dir"`
	Reports  int        `json:"reports"`
	Valid    int        `json:"valid"`
	Rejected []Rejected `json:"rejected"`
	Verdicts []Verdict  `json:"verdicts"`
	Groups   []Group    `json:"findings"`
}

// Verdict is the recomputed verdict of one valid report.
type Verdict struct {
	Path    string `json:"path"`
	Persona string `json:"persona"`
	RunID   string `json:"runId"`
	Verdict string `json:"verdict"`
}

// Confirmed returns the confirmed groups.
func (r *Result) Confirmed() []Group {
	var out []Group
	for _, g := range r.Groups {
		if g.Confirmed {
			out = append(out, g)
		}
	}
	return out
}

// Check validates every report.json under dir and groups their findings.
// It returns an error only when the inputs cannot be read at all.
func Check(dir string, opts Options) (*Result, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("read reports: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("read reports: %s is not a directory", dir)
	}
	failed, err := loadWebResult(opts.WebResult)
	if err != nil {
		return nil, err
	}
	paths, err := findReports(dir)
	if err != nil {
		return nil, err
	}
	res := &Result{Dir: dir, Reports: len(paths), Rejected: []Rejected{}, Verdicts: []Verdict{}, Groups: []Group{}}
	var valid []loaded
	for _, p := range paths {
		rel, _ := filepath.Rel(dir, p)
		l, problems := loadReport(p, opts.Personas, failed)
		if len(problems) > 0 {
			res.Rejected = append(res.Rejected, Rejected{Path: rel, Rule: RuleReport, Problems: problems})
			continue
		}
		l.rel = rel
		valid = append(valid, l)
		res.Verdicts = append(res.Verdicts, Verdict{Path: rel, Persona: l.report.Persona.ID, RunID: l.report.RunID, Verdict: l.report.Verdict})
	}
	res.Valid = len(valid)
	res.Groups = group(valid)
	return res, nil
}

type loaded struct {
	rel    string
	report Report
	// checks maps a finding index to the failed site checks it names.
	checks map[int][]string
}

func findReports(dir string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && d.Name() == ReportFile {
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read reports: %w", err)
	}
	slices.Sort(out)
	return out, nil
}

// loadReport returns the report and every problem found in it.
func loadReport(path, personas string, failed map[string]bool) (loaded, []string) {
	l := loaded{checks: map[int][]string{}}
	data, err := os.ReadFile(path)
	if err != nil {
		return l, []string{err.Error()}
	}
	if err := schema.ValidateJSON(schema.PersonaReport, data); err != nil {
		if ve, ok := errors.AsType[*schema.ValidationError](err); ok {
			return l, ve.Problems
		}
		return l, []string{err.Error()}
	}
	if err := decodeStrict(data, &l.report); err != nil {
		return l, []string{err.Error()}
	}
	r := &l.report
	dir := filepath.Dir(path)
	problems := stepProblems(r, dir)
	problems = append(problems, verdictProblems(r)...)
	problems = append(problems, evidenceProblems(&l, dir, failed)...)
	if personas != "" {
		problems = append(problems, personaProblems(r, personas)...)
	}
	return l, problems
}

// stepProblems checks the numbering, the screenshots and the irritation count.
func stepProblems(r *Report, dir string) []string {
	var out []string
	confused := 0
	for i, s := range r.Steps {
		if s.N != i+1 {
			out = append(out, fmt.Sprintf("steps[%d]: n is %d, want %d (steps are numbered from 1 without gaps)", i, s.N, i+1))
		}
		if s.Confused {
			confused++
		}
		if msg := fileProblem(dir, s.Screenshot); msg != "" {
			out = append(out, fmt.Sprintf("step %d: screenshot %s", s.N, msg))
		}
	}
	if r.Irritation != confused {
		out = append(out, fmt.Sprintf("irritationCount is %d, but %d steps are marked confused", r.Irritation, confused))
	}
	if m := r.SuccessCheck.MetAtStep; m > len(r.Steps) {
		out = append(out, fmt.Sprintf("successCheck.metAtStep is %d, but the report has %d steps", m, len(r.Steps)))
	}
	return out
}

// verdictProblems compares the stored verdict with the one the steps give,
// and flags steps taken after the persona had to stop.
func verdictProblems(r *Report) []string {
	var out []string
	verdict, stopAt := ComputeVerdict(r)
	if verdict != r.Verdict {
		out = append(out, fmt.Sprintf("verdict is %q, but the steps give %q (%s)", r.Verdict, verdict, explain(r, stopAt)))
	}
	if stopAt > 0 && len(r.Steps) > stopAt {
		out = append(out, fmt.Sprintf("the persona had to stop after step %d (%s), but the report goes on to step %d", stopAt, explain(r, stopAt), len(r.Steps)))
	}
	return out
}

// evidenceProblems checks the evidence of every finding and records which
// failed site checks back it.
func evidenceProblems(l *loaded, dir string, failed map[string]bool) []string {
	var out []string
	for i, f := range l.report.Findings {
		for _, ev := range f.Evidence {
			switch ev.Kind {
			case "screenshot":
				if msg := fileProblem(dir, ev.Path); msg != "" {
					out = append(out, fmt.Sprintf("findings[%d] %q: screenshot %s", i, f.Title, msg))
				}
			case "step":
				if ev.Step > len(l.report.Steps) {
					out = append(out, fmt.Sprintf("findings[%d] %q: evidence names step %d, but the report has %d steps", i, f.Title, ev.Step, len(l.report.Steps)))
				}
			case "check":
				if id := ev.Rule + " " + ev.Route; failed[id] {
					l.checks[i] = append(l.checks[i], id)
				}
			}
		}
	}
	return out
}

func explain(r *Report, stopAt int) string {
	if stopAt == 0 {
		return fmt.Sprintf("no limit reached and the success check result is %q", r.SuccessCheck.Result)
	}
	return fmt.Sprintf("irritation threshold %d, attention budget %d steps, success check %q at step %d",
		r.Persona.IrritationThreshold, r.Persona.AttentionBudgetSteps, r.SuccessCheck.Result, r.SuccessCheck.MetAtStep)
}

// fileProblem says what is wrong with an evidence path, or "" when the file
// exists inside the report directory.
func fileProblem(dir, rel string) string {
	if !filepath.IsLocal(rel) {
		return fmt.Sprintf("%q is outside the report directory", rel)
	}
	info, err := os.Stat(filepath.Join(dir, rel))
	switch {
	case err != nil:
		return fmt.Sprintf("%q does not exist", rel)
	case !info.Mode().IsRegular() || info.Size() == 0:
		return fmt.Sprintf("%q is not a non-empty file", rel)
	}
	return ""
}

func personaProblems(r *Report, dir string) []string {
	path := filepath.Join(dir, r.Persona.ID+".yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return []string{fmt.Sprintf("persona %q: no brief at %s", r.Persona.ID, path)}
	}
	js, err := schema.ValidateYAML(schema.Persona, data)
	if err != nil {
		return []string{fmt.Sprintf("persona brief %s: %v", path, err)}
	}
	var p Brief
	if err := decodeStrict(js, &p); err != nil {
		return []string{fmt.Sprintf("persona brief %s: %v", path, err)}
	}
	var out []string
	if p.ID != r.Persona.ID {
		out = append(out, fmt.Sprintf("persona brief %s has id %q, want %q", path, p.ID, r.Persona.ID))
	}
	if p.IrritationThreshold != r.Persona.IrritationThreshold {
		out = append(out, fmt.Sprintf("persona.irritationThreshold is %d, the brief says %d", r.Persona.IrritationThreshold, p.IrritationThreshold))
	}
	if p.AttentionBudget.Steps != r.Persona.AttentionBudgetSteps {
		out = append(out, fmt.Sprintf("persona.attentionBudgetSteps is %d, the brief says %d", r.Persona.AttentionBudgetSteps, p.AttentionBudget.Steps))
	}
	return out
}

// Key is the grouping key of a finding: the persona, the page (path and
// hash route), the category and the element, normalised so that two runs
// describing the same element in the snapshot's words fall together.
func Key(persona string, f Finding) string {
	page := f.URL
	if u, err := url.Parse(f.URL); err == nil {
		page = u.Path
		if page == "" {
			page = "/"
		}
		if strings.HasPrefix(u.Fragment, "/") {
			page += "#" + strings.TrimSuffix(u.Fragment, "/")
		}
	}
	target := strings.Join(strings.Fields(strings.ToLower(strings.NewReplacer(`"`, "", "'", "", "“", "", "”", "", "‘", "", "’", "").Replace(f.Target))), " ")
	return persona + "|" + page + "|" + f.Category + "|" + target
}

var severityRank = map[string]int{"blocker": 3, "major": 2, "minor": 1}

func group(reports []loaded) []Group {
	byKey := map[string]*Group{}
	var order []string
	for _, l := range reports {
		for i, f := range l.report.Findings {
			k := Key(l.report.Persona.ID, f)
			g, ok := byKey[k]
			if !ok {
				g = &Group{
					Key: k, Persona: l.report.Persona.ID, Title: f.Title, Severity: f.Severity, Category: f.Category,
					URL: f.URL, Target: f.Target, Expected: f.Expected, Reproduction: f.Reproduction,
				}
				byKey[k] = g
				order = append(order, k)
			}
			g.add(l, f, l.checks[i])
		}
	}
	out := make([]Group, 0, len(order))
	for _, k := range order {
		g := byKey[k]
		g.decide()
		out = append(out, *g)
	}
	slices.SortStableFunc(out, compareGroups)
	return out
}

// add merges one finding of one report into the group.
func (g *Group) add(l loaded, f Finding, checks []string) {
	if severityRank[f.Severity] > severityRank[g.Severity] {
		g.Severity = f.Severity
	}
	g.Runs = appendNew(g.Runs, l.report.RunID)
	g.Reports = appendNew(g.Reports, l.rel)
	for _, c := range checks {
		g.Checks = appendNew(g.Checks, c)
	}
}

// decide applies U-16: a failed site check or MinRuns runs confirm a group.
func (g *Group) decide() {
	switch {
	case len(g.Checks) > 0:
		g.Confirmed = true
		g.Why = "failed site check " + strings.Join(g.Checks, ", ")
	case len(g.Runs) >= MinRuns:
		g.Confirmed = true
		g.Why = fmt.Sprintf("reproduced in %d runs", len(g.Runs))
	default:
		g.Why = fmt.Sprintf("seen in %d of the %d runs U-16 needs, and no failed site check", len(g.Runs), MinRuns)
	}
}

func appendNew(list []string, s string) []string {
	if slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

// compareGroups puts confirmed groups first, then the most severe.
func compareGroups(a, b Group) int {
	if a.Confirmed != b.Confirmed {
		if a.Confirmed {
			return -1
		}
		return 1
	}
	if d := severityRank[b.Severity] - severityRank[a.Severity]; d != 0 {
		return d
	}
	return strings.Compare(a.Key, b.Key)
}
