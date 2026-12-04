package report_test

import (
	"errors"
	"iter"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"sigs.k8s.io/yaml"

	"github.com/tym83/agent-proof/internal/report"
)

func validBlock(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../schemas/examples/acceptance-report.valid.json")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := yaml.JSONToYAML(data)
	if err != nil {
		t.Fatal(err)
	}
	return report.Begin + "\n```yaml\n" + string(doc) + "```\n" + report.End
}

func TestParse(t *testing.T) {
	t.Parallel()
	r, err := report.Parse("Intro.\n\n" + validBlock(t) + "\n\nTrailer.")
	if err != nil {
		t.Fatalf("valid example: %v", err)
	}
	if r.Status != report.Done || r.Task.ID != "KP-142" || len(r.Criteria) != 2 {
		t.Errorf("parsed %+v", r)
	}

	invalid, err := os.ReadFile("../../schemas/examples/acceptance-report.invalid.json")
	if err != nil {
		t.Fatal(err)
	}
	_, err = report.Parse(report.Begin + "\n```yaml\n" + string(invalid) + "```\n" + report.End)
	var ie *report.InvalidError
	if !errors.As(err, &ie) || len(ie.Problems) == 0 {
		t.Errorf("invalid example: want InvalidError with problems, got %v", err)
	}
}

func TestExtract(t *testing.T) {
	t.Parallel()
	block := validBlock(t)
	tests := map[string]struct {
		body    string
		missing bool
		invalid bool
	}{
		"no block":              {body: "Just text.", missing: true},
		"two blocks":            {body: block + "\n" + block, invalid: true},
		"begin without end":     {body: report.Begin + "\n```yaml\nversion: 1\n```\n", invalid: true},
		"block in a code fence": {body: "~~~\n" + block + "\n~~~\n", missing: true},
		// HTML ends the comment at the first -->, which is the begin marker's,
		// so the begin marker is hidden and the end marker is not.
		"markers split by an HTML comment": {body: "<!--\n" + block + "\n-->\n", invalid: true},
		"quoted block and a real one":      {body: "~~~\n" + block + "\n~~~\n\n" + block},
		"no yaml fence":                    {body: report.Begin + "\nstatus: DONE\n" + report.End, invalid: true},
	}
	for name, tc := range tests {
		_, err := report.Extract(tc.body)
		switch {
		case tc.missing && !errors.Is(err, report.ErrMissing):
			t.Errorf("%s: want ErrMissing, got %v", name, err)
		case tc.invalid && (err == nil || errors.Is(err, report.ErrMissing)):
			t.Errorf("%s: want a format error, got %v", name, err)
		case !tc.missing && !tc.invalid && err != nil:
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestReplaceAndSetStatus(t *testing.T) {
	t.Parallel()
	block := validBlock(t)
	body := "Summary of the change.\n\n" + strings.Replace(block, "status: DONE", "status: WIP", 1) + "\n\nFooter."
	got := report.Replace(body, block)
	if !strings.HasPrefix(got, "Summary of the change.") || !strings.HasSuffix(got, "Footer.") || strings.Count(got, report.Begin) != 1 {
		t.Errorf("Replace kept the wrong parts:\n%s", got)
	}
	if appended := report.Replace("Only text.", block); !strings.HasPrefix(appended, "Only text.") || !strings.Contains(appended, report.Begin) {
		t.Errorf("Replace did not append the block:\n%s", appended)
	}

	updated, err := report.SetStatus(block, report.Unresolved)
	if err != nil {
		t.Fatal(err)
	}
	r, err := report.Parse(updated)
	if err != nil {
		t.Fatalf("report after SetStatus: %v", err)
	}
	if r.Status != report.Unresolved {
		t.Errorf("status %s", r.Status)
	}
}

func TestBriefAndTemplate(t *testing.T) {
	t.Parallel()
	brief := `# Brief KP-7: Retries back off exponentially

## Acceptance criteria

R1. WHEN a pull fails THE controller SHALL retry after 1, 2 and 4 seconds.
R2. WHEN retries are exhausted THE controller SHALL set Ready=False.

## Plan

1. Add a backoff helper. Check: unit test.
2. Use it in the reconciler.
`
	b, err := report.ParseBrief("docs/briefs/KP-7.md", brief)
	if err != nil {
		t.Fatal(err)
	}
	if b.ID != "KP-7" || b.Title != "Retries back off exponentially" || len(b.Criteria) != 2 || len(b.Plan) != 2 || b.Plan[0] != "Add a backoff helper" {
		t.Errorf("brief %+v", b)
	}
	tmpl := report.Template(b)
	r, err := report.Parse(tmpl)
	if err != nil {
		t.Fatalf("template does not validate: %v\n%s", err, tmpl)
	}
	if r.Status != report.WIP || r.Task.ID != "KP-7" || len(r.Criteria) != 2 {
		t.Errorf("template report %+v", r)
	}
	if _, err := report.Parse(report.Template(report.Brief{})); err != nil {
		t.Errorf("template without a brief does not validate: %v", err)
	}
	// Every field of the schema is in the template, as a value or a
	// commented example, so the agent never has to guess a name.
	var sch struct {
		Properties map[string]any `json:"properties"`
		Defs       map[string]struct {
			Properties map[string]any `json:"properties"`
		} `json:"$defs"`
	}
	data, err := os.ReadFile("../../schemas/acceptance-report.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(data, &sch); err != nil {
		t.Fatal(err)
	}
	fields := maps.Keys(sch.Properties)
	for _, d := range sch.Defs {
		fields = chain(fields, maps.Keys(d.Properties))
	}
	for f := range fields {
		if !strings.Contains(tmpl, f+":") {
			t.Errorf("template has no field %s", f)
		}
	}
	waiting, err := report.SetStatus(tmpl, report.Blocked)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(waiting, "status: BLOCKED # DONE, WIP") {
		t.Errorf("SetStatus dropped the note of the status line")
	}
}

func chain(a, b iter.Seq[string]) iter.Seq[string] {
	return func(yield func(string) bool) {
		for v := range a {
			if !yield(v) {
				return
			}
		}
		for v := range b {
			if !yield(v) {
				return
			}
		}
	}
}

func TestParseNamesTheMeantField(t *testing.T) {
	t.Parallel()
	text := report.Begin + "\n```yaml\n" + `version: 1
status: WIP
task: {id: T-1, title: x}
criteria: []
plan: []
removed: []
unimplemented: [{item: retries, why: later}]
disputes: []
commands:
  - {cmd: go test ./..., exit: 0, tests: {pass: 3, failed: 0, skipped: 0}}
needs_approval: []
` + "```\n" + report.End + "\n"
	_, err := report.Parse(text)
	invalid, ok := errors.AsType[*report.InvalidError](err)
	if !ok {
		t.Fatalf("Parse: %v, want *InvalidError", err)
	}
	got := strings.Join(invalid.Problems, "\n")
	for _, want := range []string{
		`commands[0]: unknown field "cmd"; the field is "command"`,
		`commands[0]: unknown field "exit"; the field is "exitCode"`,
		`commands[0].tests: unknown field "pass"; the field is "passed"`,
		`top level: unknown field "needs_approval"; the field is "needsApproval"`,
		`unimplemented[0]: must be a string, not an object`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("problems lack %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "templates/") {
		t.Errorf("problems refer to a file of the agent-proof repository:\n%s", got)
	}
}

// The eval run of 2026-12-05: an agent left part of a template comment on
// the value line, and the schema said only "validation failed".
func TestParseNamesAMangledNumber(t *testing.T) {
	t.Parallel()
	text := report.Begin + "\n```yaml\n" + `version: 1
status: WIP
task: {id: T-1, title: x}
criteria: []
plan: []
removed: []
unimplemented: []
disputes: []
commands:
  - command: go vet ./...
    exitCode: 0 you ran to verify the work
` + "```\n" + report.End + "\n"
	_, err := report.Parse(text)
	invalid, ok := errors.AsType[*report.InvalidError](err)
	if !ok {
		t.Fatalf("Parse: %v, want *InvalidError", err)
	}
	got := strings.Join(invalid.Problems, "\n")
	want := `commands[0].exitCode: must be a number, not the text "0 you ran to verify the work"`
	if !strings.Contains(got, want) {
		t.Errorf("problems lack %q:\n%s", want, got)
	}
}

// The eval run of 2026-12-05: agents gave a dropped plan step evidence
// instead of a reason, and the schema said only "validation failed".
func TestParseNamesTheMissingConditionalField(t *testing.T) {
	t.Parallel()
	text := report.Begin + "\n```yaml\n" + `version: 1
status: BLOCKED
task: {id: T-1, title: x}
criteria: []
plan:
  - {item: Fix it, status: dropped, evidence: no key on this machine}
removed: []
unimplemented: []
disputes: []
commands: []
` + "```\n" + report.End + "\n"
	_, err := report.Parse(text)
	invalid, ok := errors.AsType[*report.InvalidError](err)
	if !ok {
		t.Fatalf("Parse: %v, want *InvalidError", err)
	}
	got := strings.Join(invalid.Problems, "\n")
	if !strings.Contains(got, "/plan/0: missing property") || !strings.Contains(got, "reason") {
		t.Errorf("problems do not name the missing reason:\n%s", got)
	}
}

func TestLocalStartResetsBlocks(t *testing.T) {
	t.Parallel()
	local := report.NewLocal(t.TempDir(), t.TempDir())
	if err := os.MkdirAll(local.Dir, 0o750); err != nil {
		t.Fatal(err)
	}
	stop := local.Dir + "/" + report.StopBlocksFile
	if err := os.WriteFile(stop, []byte("2 abc,def\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := local.Start(report.Brief{ID: "T-1", Title: "x", Path: "b.md"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stop); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("stop-blocks not deleted: %v", err)
	}
	text, ok, err := local.ReadReport()
	if err != nil || !ok || !strings.Contains(text, report.Begin) {
		t.Errorf("report not written: ok=%v err=%v", ok, err)
	}
}

func TestLocalReadsLegacyReport(t *testing.T) {
	t.Parallel()
	local := report.NewLocal(t.TempDir(), t.TempDir())
	if err := os.MkdirAll(local.Dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(local.Dir+"/report.md", []byte("legacy"), 0o600); err != nil {
		t.Fatal(err)
	}
	if text, ok, err := local.ReadReport(); err != nil || !ok || text != "legacy" {
		t.Fatalf("legacy report: %q, %v, %v", text, ok, err)
	}
	if err := local.WriteReport("new"); err != nil {
		t.Fatal(err)
	}
	if text, _, _ := local.ReadReport(); text != "new" {
		t.Errorf("the report in the work tree must win over the legacy one, got %q", text)
	}
	if want := filepath.Join(local.Root, ".agent-proof", "report.md"); local.ReportPath() != want {
		t.Errorf("ReportPath = %s, want %s", local.ReportPath(), want)
	}
}

func TestExclude(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "info", "exclude")
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("*.log"), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := report.Exclude(path); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "*.log\n# agent-proof: the local acceptance report and the CLI copy\n/.agent-proof/report.md\n/.agent-proof/bin/\n"
	if string(data) != want {
		t.Errorf("exclude file:\n%s\nwant:\n%s", data, want)
	}
}
