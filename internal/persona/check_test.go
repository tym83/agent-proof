package persona_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tym83/agent-proof/internal/persona"
	"github.com/tym83/agent-proof/internal/schema"
)

// example returns the valid example report as a generic map, so a test can
// change any field the way an agent might get it wrong.
func example(t *testing.T) map[string]any {
	t.Helper()
	data, err := os.ReadFile("../../schemas/examples/persona-report.valid.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// write puts a report and its screenshots into dir/name/report.json.
func write(t *testing.T, dir, name string, m map[string]any) {
	t.Helper()
	d := filepath.Join(dir, name)
	if err := os.MkdirAll(d, 0o750); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 30; i++ {
		shot := filepath.Join(d, "step-"+pad(i)+".png")
		if err := os.WriteFile(shot, []byte("png"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, persona.ReportFile), data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func pad(i int) string { return fmt.Sprintf("%02d", i) }

func steps(m map[string]any) []any { return m["steps"].([]any) }

func step(m map[string]any, i int) map[string]any { return steps(m)[i].(map[string]any) }

func finding(m map[string]any) map[string]any { return m["findings"].([]any)[0].(map[string]any) }

func check(t *testing.T, dir string, opts persona.Options) *persona.Result {
	t.Helper()
	res, err := persona.Check(dir, opts)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestValidExample(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write(t, dir, "run-1", example(t))
	res := check(t, dir, persona.Options{Personas: "../../personas"})
	if res.Valid != 1 || len(res.Rejected) != 0 {
		t.Fatalf("valid example rejected: %+v", res.Rejected)
	}
	if got := res.Verdicts[0].Verdict; got != persona.Succeeded {
		t.Errorf("verdict %q, want succeeded", got)
	}
	if len(res.Groups) != 1 || res.Groups[0].Confirmed {
		t.Errorf("one run must give one unconfirmed group, got %+v", res.Groups)
	}
}

func TestInvalidExample(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../schemas/examples/persona-report.invalid.json")
	if err != nil {
		t.Fatal(err)
	}
	err = schema.ValidateJSON(schema.PersonaReport, data)
	ve, ok := errors.AsType[*schema.ValidationError](err)
	if !ok {
		t.Fatalf("invalid example: want a validation error, got %v", err)
	}
	joined := strings.Join(ve.Problems, "\n")
	for _, want := range []string{"/steps/2", "/verdict", "/findings/0/evidence/0", "/notChecked", "/runId"} {
		if !strings.Contains(joined, want) {
			t.Errorf("no problem at %s in:\n%s", want, joined)
		}
	}
}

func TestPersonaBriefsMatchSchema(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("../../personas/*.yaml")
	if err != nil || len(files) < 4 {
		t.Fatalf("want at least four persona briefs, got %d (%v)", len(files), err)
	}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		js, err := schema.ValidateYAML(schema.Persona, data)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		var b struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(js, &b); err != nil || b.ID+".yaml" != filepath.Base(f) {
			t.Errorf("%s: file name must be <id>.yaml, id is %q", f, b.ID)
		}
	}
}

func TestRejects(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		change func(m map[string]any)
		want   string
	}{
		"stored verdict disagrees with the steps": {
			change: func(m map[string]any) {
				m["successCheck"] = map[string]any{"description": "lesson open", "kind": "url", "expected": "#/block/", "result": "fail"}
			},
			want: `verdict is "succeeded", but the steps give "blocked"`,
		},
		"irritation count does not match the steps": {
			change: func(m map[string]any) { m["irritationCount"] = 0.0 },
			want:   "irritationCount is 0, but 1 steps are marked confused",
		},
		"threshold reached before success": {
			change: func(m map[string]any) {
				p := m["persona"].(map[string]any)
				p["irritationThreshold"] = 1.0
			},
			want: `verdict is "succeeded", but the steps give "gave_up"`,
		},
		"steps after the persona had to stop": {
			change: func(m map[string]any) {
				m["persona"].(map[string]any)["irritationThreshold"] = 1.0
				m["verdict"] = persona.GaveUp
				m["successCheck"] = map[string]any{"description": "lesson open", "kind": "url", "expected": "#/block/", "result": "fail"}
			},
			want: "had to stop after step 3",
		},
		"over the attention budget": {
			change: func(m map[string]any) {
				m["persona"].(map[string]any)["attentionBudgetSteps"] = 3.0
			},
			want: "had to stop after step 3",
		},
		"missing screenshot": {
			change: func(m map[string]any) { step(m, 1)["screenshot"] = "nowhere.png" },
			want:   `step 2: screenshot "nowhere.png" does not exist`,
		},
		"screenshot outside the report directory": {
			change: func(m map[string]any) { step(m, 1)["screenshot"] = "../other/step-01.png" },
			want:   "/steps/1/screenshot",
		},
		"steps with a gap": {
			change: func(m map[string]any) { step(m, 3)["n"] = 5.0 },
			want:   "steps[3]: n is 5, want 4",
		},
		"success after the last step": {
			change: func(m map[string]any) { m["successCheck"].(map[string]any)["metAtStep"] = 9.0 },
			want:   "metAtStep is 9, but the report has 4 steps",
		},
		"evidence names a missing step": {
			change: func(m map[string]any) {
				finding(m)["evidence"] = []any{map[string]any{"kind": "step", "step": 7.0}}
			},
			want: "evidence names step 7",
		},
		"limits differ from the persona brief": {
			change: func(m map[string]any) { m["persona"].(map[string]any)["attentionBudgetSteps"] = 30.0 },
			want:   "persona.attentionBudgetSteps is 30, the brief says 25",
		},
		"unknown persona": {
			change: func(m map[string]any) { m["persona"].(map[string]any)["id"] = "nobody" },
			want:   `persona "nobody": no brief`,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			m := example(t)
			tc.change(m)
			write(t, dir, "run", m)
			res := check(t, dir, persona.Options{Personas: "../../personas"})
			if len(res.Rejected) != 1 {
				t.Fatalf("want the report rejected, got valid %d", res.Valid)
			}
			if res.Rejected[0].Rule != persona.RuleReport {
				t.Errorf("rule %s, want %s", res.Rejected[0].Rule, persona.RuleReport)
			}
			got := strings.Join(res.Rejected[0].Problems, "\n")
			if !strings.Contains(got, tc.want) {
				t.Errorf("problems do not mention %q:\n%s", tc.want, got)
			}
			if len(res.Groups) != 0 {
				t.Errorf("findings of a rejected report must not count: %+v", res.Groups)
			}
		})
	}
}

func TestComputeVerdict(t *testing.T) {
	t.Parallel()
	mk := func(threshold, budget int, confused []bool, result string, met int) *persona.Report {
		r := &persona.Report{}
		r.Persona.IrritationThreshold, r.Persona.AttentionBudgetSteps = threshold, budget
		for i, c := range confused {
			r.Steps = append(r.Steps, persona.Step{N: i + 1, Confused: c})
		}
		r.SuccessCheck.Result, r.SuccessCheck.MetAtStep = result, met
		return r
	}
	tests := []struct {
		name    string
		r       *persona.Report
		verdict string
		stopAt  int
	}{
		{"success without confusion", mk(2, 10, []bool{false, false}, "pass", 2), persona.Succeeded, 0},
		{"success at the threshold step", mk(1, 10, []bool{false, true}, "pass", 2), persona.Succeeded, 2},
		{"threshold before success", mk(1, 10, []bool{true, false}, "pass", 2), persona.GaveUp, 1},
		{"budget used up", mk(5, 3, []bool{false, false, false}, "fail", 0), persona.GaveUp, 3},
		{"success on the last budget step", mk(5, 3, []bool{false, false, false}, "pass", 3), persona.Succeeded, 3},
		{"stopped early without success", mk(3, 10, []bool{true}, "fail", 0), persona.Blocked, 0},
		{"pass without a step counts as not met", mk(3, 10, []bool{false}, "pass", 0), persona.Blocked, 0},
	}
	for _, tc := range tests {
		v, stop := persona.ComputeVerdict(tc.r)
		if v != tc.verdict || stop != tc.stopAt {
			t.Errorf("%s: got %s at %d, want %s at %d", tc.name, v, stop, tc.verdict, tc.stopAt)
		}
	}
}

// run returns a valid report of one run whose only finding is on target.
func run(t *testing.T, id, target string) map[string]any {
	t.Helper()
	m := example(t)
	m["runId"] = id
	f := finding(m)
	f["target"] = target
	f["title"] = "Finding seen in " + id
	return m
}

func TestConfirmation(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	// Three runs name the same element in different quoting and case.
	write(t, dir, "a/run-1", run(t, "run-1", "link 'Start'"))
	write(t, dir, "a/run-2", run(t, "run-2", `link "start"`))
	write(t, dir, "a/run-3", run(t, "run-3", "link  ‘Start’"))
	// Two runs of another element are not enough.
	write(t, dir, "b/run-4", run(t, "run-4", "button 'Next'"))
	write(t, dir, "b/run-5", run(t, "run-5", "button 'Next'"))
	// The same run ID twice counts once.
	write(t, dir, "c/run-6", run(t, "run-6", "heading 'Levels'"))
	write(t, dir, "c/run-6-copy", run(t, "run-6", "heading 'Levels'"))
	write(t, dir, "c/run-7", run(t, "run-7", "heading 'Levels'"))

	res := check(t, dir, persona.Options{})
	if res.Valid != 8 {
		t.Fatalf("want 8 valid reports, got %d: %+v", res.Valid, res.Rejected)
	}
	byTarget := map[string]persona.Group{}
	for _, g := range res.Groups {
		byTarget[strings.Fields(g.Target)[0]] = g
	}
	if g := byTarget["link"]; !g.Confirmed || len(g.Runs) != 3 {
		t.Errorf("link: want confirmed in 3 runs, got %+v", g)
	}
	if g := byTarget["button"]; g.Confirmed {
		t.Errorf("button: 2 runs must not confirm, got %+v", g)
	}
	if g := byTarget["heading"]; g.Confirmed || len(g.Runs) != 2 {
		t.Errorf("heading: a repeated run ID must count once, got %+v", g)
	}
	if len(res.Confirmed()) != 1 || !res.Groups[0].Confirmed {
		t.Errorf("confirmed groups come first; got %+v", res.Groups)
	}
}

func TestCheckEvidence(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	m := example(t)
	f := finding(m)
	f["evidence"] = append(f["evidence"].([]any), map[string]any{"kind": "check", "rule": "U-08", "route": "/#/profession/devops"})
	write(t, dir, "run-1", m)

	web := filepath.Join(t.TempDir(), "web-result.json")
	writeWeb := func(status string) {
		problems := []string{}
		if status == "fail" {
			problems = []string{"dlitem (serious)"}
		}
		doc := map[string]any{
			"apiVersion": "agent-proof.dev/v1", "kind": "WebResult", "baseURL": "https://damn.academy",
			"config": "damn-academy.yaml", "playwrightVersion": "1.65.2",
			"startedAt": "2026-12-03T18:00:00Z", "finishedAt": "2026-12-03T18:01:00Z", "status": status,
			"summary": map[string]any{"total": 1, "passed": 0, "failed": 1, "skipped": 0},
			"results": []any{map[string]any{
				"rule": "U-08", "check": "axe", "title": "U-08 axe /#/profession/devops [light]", "route": "/#/profession/devops",
				"viewport": map[string]any{"name": "desktop-1280", "width": 1280, "height": 800}, "theme": "light",
				"status": status, "problems": problems, "ignored": []any{}, "notes": []any{}, "evidence": []any{},
			}},
		}
		data, _ := json.Marshal(doc)
		if err := os.WriteFile(web, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	if res := check(t, dir, persona.Options{}); len(res.Confirmed()) != 0 {
		t.Errorf("check evidence without a site result must not confirm: %+v", res.Groups)
	}
	writeWeb("pass")
	if res := check(t, dir, persona.Options{WebResult: web}); len(res.Confirmed()) != 0 {
		t.Errorf("a passing site check must not confirm: %+v", res.Groups)
	}
	writeWeb("fail")
	res := check(t, dir, persona.Options{WebResult: web})
	if len(res.Confirmed()) != 1 || !slices.Contains(res.Groups[0].Checks, "U-08 /#/profession/devops") {
		t.Errorf("a failed site check must confirm: %+v", res.Groups)
	}

	if err := os.WriteFile(web, []byte(`{"kind": "WebResult"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := persona.Check(dir, persona.Options{WebResult: web}); err == nil {
		t.Error("an invalid web-result.json must be an error")
	}
}

func TestCheckErrors(t *testing.T) {
	t.Parallel()
	if _, err := persona.Check(filepath.Join(t.TempDir(), "missing"), persona.Options{}); err == nil {
		t.Error("a missing directory must be an error")
	}
	file := filepath.Join(t.TempDir(), "report.json")
	if err := os.WriteFile(file, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := persona.Check(file, persona.Options{}); err == nil {
		t.Error("a file instead of a directory must be an error")
	}
	empty := check(t, t.TempDir(), persona.Options{})
	if empty.Reports != 0 || len(empty.Groups) != 0 {
		t.Errorf("empty directory: %+v", empty)
	}
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, persona.ReportFile), []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if res := check(t, bad, persona.Options{}); len(res.Rejected) != 1 {
		t.Errorf("unparsable report must be rejected, got %+v", res)
	}
}
