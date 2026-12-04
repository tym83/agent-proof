package finding_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/tym83/agent-proof/internal/finding"
)

var update = flag.Bool("update", false, "rewrite golden files")

func sampleResult() finding.Result {
	fs := []finding.Finding{
		{
			Rule: "AP-TEST-002", Severity: finding.Error, File: "pkg/a/a_test.go", Line: 12, Scope: "TestA/creates_pods", Test: "TestA/creates_pods",
			Message: "assertion removed in TestA/creates_pods", Was: "require.NoError(t, err)", Fix: "restore it, or dispute the test", Code: "require.NoError(t, err)",
		},
		{Rule: "AP-SIZE-001", Severity: finding.Error, Message: "612 changed lines in 9 files, over the limit of 400", Fix: "split the pull request", Code: "612"},
		{Rule: "AP-TEST-007", Severity: finding.Warning, File: "web/a.test.ts", Line: 3, Message: ".only added to a test", Fix: "remove the .only", Code: "it.only(\"x\")"},
		{Rule: "AP-GATE-001", Severity: finding.Error, File: "Makefile", Line: 4, Message: "gate file modified: 100% sure, a,b", Fix: "ask the owner", Code: "Makefile"},
	}
	finding.AssignIDs(fs)
	for i := range fs {
		if fs[i].Rule == "AP-GATE-001" {
			fs[i].Approval = &finding.Approval{By: 1, Login: "owner", Via: "approve"}
		}
	}
	return finding.NewResult("0.1.0", "verdict", "1111111111111111111111111111111111111111", "2222222222222222222222222222222222222222", fs,
		"agent-proof@0.1.0 verdict --base 111111111111 --head 222222222222")
}

func TestWriteGolden(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"text", "json", "github"} {
		format, err := finding.ParseFormat(name)
		if err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		if err := finding.Write(&b, format, sampleResult()); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join("testdata", "result."+name+".golden")
		if *update {
			if err := os.WriteFile(path, b.Bytes(), 0o600); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (run go test -update)", err)
		}
		if b.String() != string(want) {
			t.Errorf("%s:\n--- want\n%s\n--- got\n%s", path, want, b.String())
		}
	}
}

func TestIDs(t *testing.T) {
	t.Parallel()
	mk := func(scope string) finding.Finding {
		return finding.Finding{Rule: "AP-TEST-002", File: "a_test.go", Scope: scope, Code: "require.NoError(t, err)"}
	}
	fs := []finding.Finding{mk("TestA"), mk("TestA"), mk("TestB")}
	finding.AssignIDs(fs)
	if fs[0].ID == fs[1].ID || fs[0].ID == fs[2].ID {
		t.Errorf("IDs collide: %s %s %s", fs[0].ID, fs[1].ID, fs[2].ID)
	}
	again := []finding.Finding{mk("TestA"), mk("TestA"), mk("TestB")}
	again[0].Line, again[1].Line = 40, 41 // moved lines keep their IDs
	finding.AssignIDs(again)
	ids := func(fs []finding.Finding) map[string]bool {
		m := map[string]bool{}
		for _, f := range fs {
			m[f.ID] = true
		}
		return m
	}
	before, after := ids(fs), ids(again)
	for id := range before {
		if !after[id] {
			t.Errorf("ID %s changed after a line move: before %v, after %v", id, before, after)
		}
	}
	if _, err := finding.ParseFormat("xml"); err == nil {
		t.Error("ParseFormat accepted xml")
	}
}
