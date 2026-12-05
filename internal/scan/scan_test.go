package scan

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

func mustTool(t *testing.T, name string) Tool {
	t.Helper()
	tool, ok := Lookup(name)
	if !ok {
		t.Fatalf("tool %s not found", name)
	}
	return tool
}

func TestParse(t *testing.T) {
	tests := []struct {
		tool, dir, input string
		want             []Item
	}{
		{
			tool: "golangci-lint", dir: "svc",
			input: `{"Issues":[{"FromLinter":"errcheck","Text":"Error return value of ` + "`os.Remove`" + ` is not checked","Pos":{"Filename":"main.go","Line":16,"Column":11}}],"Report":{}}`,
			want:  []Item{{Tool: "golangci-lint", Rule: "errcheck", File: "svc/main.go", Line: 16, Message: "Error return value of `os.Remove` is not checked", Key: "errcheck"}},
		},
		{
			tool: "govulncheck",
			input: `{"config":{}}
{"osv":{"id":"GO-2021-0113","summary":"Out-of-bounds read in golang.org/x/text/language"}}
{"finding":{"osv":"GO-2021-0113","fixed_version":"v0.3.7","trace":[{"module":"golang.org/x/text","version":"v0.3.5","package":"golang.org/x/text/language"}]}}
{"finding":{"osv":"GO-2021-0113","fixed_version":"v0.3.7","trace":[{"module":"golang.org/x/text","version":"v0.3.5","package":"golang.org/x/text/language","function":"Parse","position":{"filename":"language/parse.go","line":33}},{"module":"example.com/advisory","package":"example.com/advisory","function":"main","position":{"filename":"main.go","line":14}}]}}
{"finding":{"osv":"GO-2022-1059","trace":[{"module":"golang.org/x/text","version":"v0.3.5","package":"golang.org/x/text/language"}]}}`,
			want: []Item{{
				Tool: "govulncheck", Rule: "GO-2021-0113", File: "main.go", Line: 14, Key: "GO-2021-0113",
				Message: "Out-of-bounds read in golang.org/x/text/language; golang.org/x/text@v0.3.5: golang.org/x/text/language.Parse is called (fixed in v0.3.7)",
			}},
		},
		{
			tool: "osv-scanner",
			input: `{"results":[{"source":{"path":"/repo/go.mod","type":"lockfile"},"packages":[{"package":{"name":"golang.org/x/text","version":"0.3.5","ecosystem":"Go"},
"vulnerabilities":[{"id":"GO-2021-0113","summary":"Out-of-bounds read"},{"id":"GHSA-ppp9-7jff-5vj2"}],"groups":[{"ids":["GO-2021-0113","GHSA-ppp9-7jff-5vj2"]}]}]}]}`,
			want: []Item{{Tool: "osv-scanner", Rule: "GO-2021-0113", File: "go.mod", Message: "Out-of-bounds read; Go golang.org/x/text@0.3.5", Key: "Go:golang.org/x/text:GO-2021-0113"}},
		},
		{
			tool: "zizmor",
			input: `[{"ident":"artipacked","desc":"credential persistence through GitHub Actions artifacts","ignored":false,"locations":[{"symbolic":{"key":{"Local":{"verbatim_path":"./.github/workflows/x.yml"}},"annotation":"does not set persist-credentials: false","kind":"Primary"},"concrete":{"location":{"start_point":{"row":5,"column":8}}}}]},
{"ident":"template-injection","desc":"ignored","ignored":true,"locations":[]}]`,
			want: []Item{{Tool: "zizmor", Rule: "artipacked", File: ".github/workflows/x.yml", Line: 6, Message: "credential persistence through GitHub Actions artifacts: does not set persist-credentials: false", Key: "artipacked"}},
		},
		{
			tool:  "vale",
			input: `{"README.md":[{"Check":"AgentProof.Hype","Line":3,"Message":"Avoid 'seamless'.","Severity":"error"}]}`,
			want:  []Item{{Tool: "vale", Rule: "AgentProof.Hype", File: "README.md", Line: 3, Message: "Avoid 'seamless'.", Key: "AgentProof.Hype"}},
		},
		{
			tool:  "gitleaks",
			input: `[{"RuleID":"generic-api-key","Description":"Generic API Key","File":"config/dev.env","StartLine":2}]`,
			want:  []Item{{Tool: "gitleaks", Rule: "generic-api-key", File: "config/dev.env", Line: 2, Message: "Generic API Key", Key: "generic-api-key"}},
		},
		{tool: "golangci-lint", input: "  \n", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.tool, func(t *testing.T) {
			got, err := mustTool(t, tt.tool).Parse([]byte(tt.input), "/repo", tt.dir)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("Parse (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseRejectsGarbage(t *testing.T) {
	if _, err := mustTool(t, "golangci-lint").Parse([]byte("not json"), "", ""); err == nil {
		t.Fatal("want an error for output that is not JSON")
	}
}

func TestPartition(t *testing.T) {
	lint := mustTool(t, "golangci-lint")
	vuln := mustTool(t, "govulncheck")
	onChanged := Item{Tool: lint.Name, Rule: "errcheck", File: "a.go", Line: 5, Key: "errcheck"}
	onOld := Item{Tool: lint.Name, Rule: "errcheck", File: "a.go", Line: 9, Key: "errcheck"}
	wholeFile := Item{Tool: lint.Name, Rule: "typecheck", File: "a.go", Key: "typecheck"}
	otherFile := Item{Tool: lint.Name, Rule: "errcheck", File: "b.go", Line: 5, Key: "errcheck"}
	changed := map[string]map[int]bool{"a.go": {5: true, 6: true}}

	sp := Partition(lint, []Item{onChanged, onOld, wholeFile, otherFile}, Scope{Changed: changed})
	if diff := cmp.Diff([]Item{onChanged, wholeFile}, sp.New); diff != "" {
		t.Errorf("new (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff([]Item{onOld, otherFile}, sp.Debt); diff != "" {
		t.Errorf("debt (-want +got):\n%s", diff)
	}

	if sp := Partition(lint, []Item{onChanged}, Scope{}); len(sp.New) != 0 || len(sp.Debt) != 1 {
		t.Errorf("without a change every finding is debt, got %+v", sp)
	}
	if sp := Partition(lint, []Item{onOld}, Scope{All: true}); len(sp.New) != 1 {
		t.Errorf("scope all makes every finding new, got %+v", sp)
	}

	known := Item{Tool: vuln.Name, Rule: "GO-1", Key: "GO-1"}
	added := Item{Tool: vuln.Name, Rule: "GO-2", Key: "GO-2"}
	sp = Partition(vuln, []Item{known, added}, Scope{Changed: changed, BaseKeys: Keys([]Item{known})})
	if len(sp.New) != 1 || sp.New[0].Rule != "GO-2" || len(sp.Debt) != 1 {
		t.Errorf("a vulnerability absent from the base is new, one present is debt; got %+v", sp)
	}
	if sp := Partition(vuln, []Item{added}, Scope{Changed: changed}); len(sp.New) != 0 {
		t.Errorf("without a base run no vulnerability is new, got %+v", sp)
	}
}

func TestWriteGitHub(t *testing.T) {
	sp := Split{
		Tool: "golangci-lint",
		New:  []Item{{Rule: "errcheck", File: "a.go", Line: 5, Message: "unchecked, really"}},
		Debt: []Item{{Rule: "errcheck"}, {Rule: "unused"}},
	}
	var strict, advisory bytes.Buffer
	WriteGitHub(&strict, sp, "error")
	WriteGitHub(&advisory, sp, "warning")
	if want := "::error file=a.go,line=5,title=golangci-lint errcheck::unchecked, really\n"; !strings.HasPrefix(strict.String(), want) {
		t.Errorf("strict annotations:\n%s\nwant prefix %q", strict.String(), want)
	}
	if !strings.HasPrefix(advisory.String(), "::warning ") {
		t.Errorf("advisory annotations must be warnings:\n%s", advisory.String())
	}
	if !strings.Contains(strict.String(), "::notice title=agent-proof golangci-lint::2 findings in existing code") {
		t.Errorf("want a notice with the debt count:\n%s", strict.String())
	}
	sum := Summary(sp, true)
	for _, want := range []string{"1 new findings in this change", "Advisory mode", "| `a.go:5` | errcheck |", "Existing code: 2 findings in 2 rules"} {
		if !strings.Contains(sum, want) {
			t.Errorf("summary lacks %q:\n%s", want, sum)
		}
	}
}

func TestBacklog(t *testing.T) {
	day1 := time.Date(2026, 12, 1, 6, 0, 0, 0, time.UTC)
	items := []Item{
		{Tool: "golangci-lint", Rule: "errcheck", File: "a.go", Line: 1, Message: "m1"},
		{Tool: "golangci-lint", Rule: "errcheck", File: "b.go", Line: 2, Message: "m2"},
		{Tool: "govulncheck", Rule: "GO-1", Message: "vuln"},
	}
	body, st := Backlog(items, State{}, day1, "0.4.0")
	if st.History[0].Total != 3 || st.History[0].Rules["golangci-lint errcheck"] != 2 {
		t.Fatalf("state %+v", st)
	}
	for _, want := range []string{"**3 findings in 2 rules.**", "| golangci-lint | errcheck | 2 |", "<summary>golangci-lint errcheck (2)</summary>", "- `a.go:1` m1"} {
		if !strings.Contains(body, want) {
			t.Errorf("body lacks %q:\n%s", want, body)
		}
	}
	parsed, err := ParseState(body)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(st, parsed); diff != "" {
		t.Fatalf("state round trip (-want +got):\n%s", diff)
	}

	day2 := day1.Add(7 * 24 * time.Hour)
	body2, st2 := Backlog(items[:1], parsed, day2, "0.4.0")
	for _, want := range []string{"Previous run (2026-12-01): 3, change -2.", "| golangci-lint | errcheck | 1 | -1 |", "| govulncheck | GO-1 | 0 | fixed (was 1) |", "Trend: 3 (2026-12-01) → 1 (2026-12-08)"} {
		if !strings.Contains(body2, want) {
			t.Errorf("second body lacks %q:\n%s", want, body2)
		}
	}
	if len(st2.History) != 2 {
		t.Errorf("history %+v", st2.History)
	}
	// A second run on the same day replaces that day's point.
	_, st3 := Backlog(nil, st2, day2, "0.4.0")
	if len(st3.History) != 2 || st3.History[1].Total != 0 {
		t.Errorf("same-day history %+v", st3.History)
	}
	empty, _ := Backlog(nil, State{}, day1, "0.4.0")
	if !strings.Contains(empty, "The backlog is empty") {
		t.Errorf("empty backlog body:\n%s", empty)
	}
}

func TestBacklogFitsIntoAnIssue(t *testing.T) {
	var items []Item
	for i := range 5000 {
		items = append(items, Item{Tool: "golangci-lint", Rule: "rule" + string(rune('a'+i%26)) + string(rune('a'+i/26%26)), File: "a.go", Line: i, Message: strings.Repeat("x", 80)})
	}
	body, _ := Backlog(items, State{}, time.Now(), "0.4.0")
	if len(body) > 65536 {
		t.Fatalf("body is %d characters, over GitHub's limit", len(body))
	}
	if _, err := ParseState(body); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "do not fit into the issue") {
		t.Error("a truncated body must say so")
	}
}
