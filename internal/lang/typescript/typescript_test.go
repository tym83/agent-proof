package typescript_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/tym83/agent-proof/internal/lang/typescript"
)

func TestMarkersAndStubs(t *testing.T) {
	t.Parallel()
	if d := cmp.Diff([]string{"only"}, typescript.TestMarkers(`it.only("x", () => {})`)); d != "" {
		t.Errorf("markers (-want +got):\n%s", d)
	}
	if got := typescript.TestMarkers(`// it.skip("x") in a comment`); len(got) != 0 {
		t.Errorf("marker in a comment: %v", got)
	}
	if !typescript.IsStub(`throw new Error("not implemented")`) || typescript.IsStub(`throw new Error("invalid input")`) {
		t.Error("IsStub")
	}
	if n := typescript.CountExpects([]byte("expect(a).toBe(1)\nexpect(b).toEqual(2)\n")); n != 2 {
		t.Errorf("CountExpects = %d", n)
	}
	for p, want := range map[string]bool{"a.test.ts": true, "a.spec.tsx": true, "src/__tests__/a.ts": true, "a.ts": false} {
		if typescript.IsTestFile(p) != want {
			t.Errorf("IsTestFile(%s) = %v", p, !want)
		}
	}
}

func TestSuppressionProblem(t *testing.T) {
	t.Parallel()
	for line, bad := range map[string]bool{
		"// eslint-disable-next-line":                                         true,
		"// eslint-disable-next-line no-console":                              true,
		"// eslint-disable-next-line no-console -- CLI output goes to stdout": false,
		"// @ts-ignore":                          true,
		"// @ts-expect-error untyped legacy API": false,
		"const a = 1":                            false,
	} {
		if got := typescript.SuppressionProblem(line) != ""; got != bad {
			t.Errorf("SuppressionProblem(%q) reports %v, want %v", line, got, bad)
		}
	}
}

func TestReadVitestReport(t *testing.T) {
	t.Parallel()
	rep := `{"numTotalTests":3,"testResults":[{"name":"/w/web/tests/a.test.ts","status":"failed","message":"",
"assertionResults":[
 {"ancestorTitles":["outer","inner"],"title":"case 2","fullName":"outer inner case 2","status":"failed","failureMessages":["AssertionError: expected 2 to be 1"]},
 {"ancestorTitles":["outer"],"title":"skipped","status":"skipped","failureMessages":[]},
 {"ancestorTitles":[],"title":"top","status":"passed","failureMessages":[]}]},
{"name":"/w/web/tests/b.test.ts","status":"failed","message":"it is not defined","assertionResults":[]}]}`
	files, ok, err := typescript.ReadVitestReport([]byte(rep))
	if err != nil || !ok {
		t.Fatalf("ReadVitestReport: ok=%v err=%v", ok, err)
	}
	want := []typescript.VitestFile{
		{Path: "/w/web/tests/a.test.ts", Failed: true, Tests: []typescript.VitestTest{
			{Name: "outer > inner > case 2", Outcome: typescript.Fail, Output: "AssertionError: expected 2 to be 1"},
			{Name: "outer > skipped", Outcome: typescript.Skip},
			{Name: "top", Outcome: typescript.Pass},
		}},
		{Path: "/w/web/tests/b.test.ts", Failed: true, Message: "it is not defined"},
	}
	if d := cmp.Diff(want, files); d != "" {
		t.Errorf("files (-want +got):\n%s", d)
	}
	for _, other := range []string{
		`{"Action":"run","Package":"example.com/m","Test":"TestA"}` + "\n" + `{"Action":"pass","Package":"example.com/m","Test":"TestA"}`,
		`{"Action":"pass","Package":"example.com/m"}`,
		"",
	} {
		if _, ok, err := typescript.ReadVitestReport([]byte(other)); ok || err != nil {
			t.Errorf("ReadVitestReport(%q) = ok %v, err %v; want not a Vitest report", other, ok, err)
		}
	}
}

func TestReadVitestList(t *testing.T) {
	t.Parallel()
	got, err := typescript.ReadVitestList([]byte(`[{"name":"outer > inner > case 1","file":"/w/web/tests/a.test.ts","location":{"line":5,"column":20}}]`))
	if err != nil {
		t.Fatal(err)
	}
	if d := cmp.Diff([]typescript.ListedTest{{Name: "outer > inner > case 1", File: "/w/web/tests/a.test.ts"}}, got); d != "" {
		t.Errorf("list (-want +got):\n%s", d)
	}
	if _, err := typescript.ReadVitestList([]byte(`[{"name":"x"}]`)); err == nil {
		t.Error("an entry without a file must be an error")
	}
}
