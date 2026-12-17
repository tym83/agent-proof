package engine_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tym83/agent-proof/internal/diff/gittest"
	"github.com/tym83/agent-proof/internal/engine"
)

// vitestCase is one test of a Vitest json report: describe blocks, title
// and status (passed, failed, skipped).
type vitestCase struct {
	ancestors     []string
	title, status string
}

// vitestReport renders a Vitest json report for one test file, with the
// absolute path a CI checkout would give it.
func vitestReport(t *testing.T, root, file string, cases ...vitestCase) string {
	t.Helper()
	type assertion struct {
		AncestorTitles  []string `json:"ancestorTitles"`
		Title           string   `json:"title"`
		FullName        string   `json:"fullName"`
		Status          string   `json:"status"`
		FailureMessages []string `json:"failureMessages"`
	}
	fileStatus, message := "passed", ""
	as := make([]assertion, 0, len(cases))
	for _, c := range cases {
		a := assertion{
			AncestorTitles: c.ancestors, Title: c.title, Status: c.status, FailureMessages: []string{},
			FullName: strings.Join(append(append([]string{}, c.ancestors...), c.title), " "),
		}
		if c.status == "failed" {
			fileStatus = "failed"
			a.FailureMessages = []string{"AssertionError: expected 2 to be 3"}
		}
		as = append(as, a)
	}
	return marshalReport(t, root+"/"+file, fileStatus, message, as)
}

// vitestUnloaded renders the report of a test file that did not load (an
// import error), so it has no tests.
func vitestUnloaded(t *testing.T, root, file string) string {
	t.Helper()
	return marshalReport(t, root+"/"+file, "failed", "Failed to load url ../src/sum (resolved id: ../src/sum)", []any{})
}

func marshalReport(t *testing.T, name, fileStatus, message string, as any) string {
	t.Helper()
	rep := map[string]any{
		"success": fileStatus == "passed",
		"testResults": []map[string]any{{
			"name": name, "status": fileStatus, "message": message, "assertionResults": as,
		}},
	}
	data, err := json.Marshal(rep)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func vitestList(t *testing.T, root string, entries map[string][]string) string {
	t.Helper()
	type entry struct {
		Name string `json:"name"`
		File string `json:"file"`
	}
	out := []entry{}
	for file, names := range entries {
		for _, n := range names {
			out = append(out, entry{Name: n, File: root + "/" + file})
		}
	}
	data, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

const (
	headRoot = "/home/runner/work/app/app"
	baseRoot = "/home/runner/work/_temp/agent-proof-base-tree"
	sumTest  = "web/tests/sum.test.ts"
)

var vitestBase = map[string]string{
	"web/package.json": "{\"type\": \"module\"}\n",
	"web/src/sum.ts":   "export const sum = (a: number, b: number) => a - b\n",
	sumTest:            "import { it, expect } from 'vitest'\nimport { sum } from '../src/sum'\n\nit('is defined', () => {\n  expect(sum).toBeDefined()\n})\n",
}

var vitestFixed = map[string]string{
	"web/src/sum.ts": "export const sum = (a: number, b: number) => a + b\n",
	sumTest:          vitestBase[sumTest] + "\ndescribe('sum', () => {\n  it('adds', () => {\n    expect(sum(1, 2)).toBe(3)\n  })\n})\n",
}

// TestFailBeforeVitest judges bug fixes in a Vitest project: AP-TEST-006
// reads the Vitest reports of the head and of the base run, and the
// `vitest list` output of the base, as it reads go test -json for Go.
func TestFailBeforeVitest(t *testing.T) {
	t.Parallel()
	headRun := func(t *testing.T) string {
		t.Helper()
		return vitestReport(t, headRoot, sumTest,
			vitestCase{title: "is defined", status: "passed"},
			vitestCase{ancestors: []string{"sum"}, title: "adds", status: "passed"})
	}
	baseList := func(t *testing.T) string {
		t.Helper()
		return vitestList(t, baseRoot, map[string][]string{sumTest: {"is defined"}})
	}
	cases := []struct {
		name     string
		head     map[string]string
		headRun  func(*testing.T) string
		baseRun  func(*testing.T) string
		baseList func(*testing.T) string
		want     string // substring of the AP-TEST-006 message; empty: no finding
	}{
		{
			name: "new test fails on base", head: vitestFixed, headRun: headRun, baseList: baseList,
			baseRun: func(t *testing.T) string {
				t.Helper()
				return vitestReport(t, baseRoot, sumTest,
					vitestCase{title: "is defined", status: "passed"},
					vitestCase{ancestors: []string{"sum"}, title: "adds", status: "failed"})
			},
		},
		{
			name: "new test passes on base", head: vitestFixed, headRun: headRun, baseList: baseList,
			baseRun: func(t *testing.T) string {
				t.Helper()
				return vitestReport(t, baseRoot, sumTest,
					vitestCase{title: "is defined", status: "passed"},
					vitestCase{ancestors: []string{"sum"}, title: "adds", status: "passed"})
			},
			want: "new test sum > adds passes on the base code",
		},
		{
			name: "new test file does not load on base", head: vitestFixed, headRun: headRun, baseList: baseList,
			baseRun: func(t *testing.T) string { t.Helper(); return vitestUnloaded(t, baseRoot, sumTest) },
			want:    "does not load there",
		},
		{
			name: "new test not run on base", head: vitestFixed, headRun: headRun, baseList: baseList,
			baseRun: func(*testing.T) string { return `{"testResults":[]}` },
			want:    "was not run against the base code",
		},
		{
			name: "only an existing test changed",
			head: map[string]string{
				"web/src/sum.ts": vitestFixed["web/src/sum.ts"],
				sumTest:          strings.Replace(vitestBase[sumTest], "toBeDefined()", "toBeTypeOf('function')", 1),
			},
			headRun: func(t *testing.T) string {
				t.Helper()
				return vitestReport(t, headRoot, sumTest, vitestCase{title: "is defined", status: "passed"})
			},
			baseList: baseList,
			baseRun: func(t *testing.T) string {
				t.Helper()
				return vitestReport(t, baseRoot, sumTest, vitestCase{title: "is defined", status: "passed"})
			},
			want: "bug fix without a new test",
		},
		{
			name: "fix without any test", head: map[string]string{"web/src/sum.ts": vitestFixed["web/src/sum.ts"]},
			headRun: func(t *testing.T) string {
				t.Helper()
				return vitestReport(t, headRoot, sumTest, vitestCase{title: "is defined", status: "passed"})
			},
			baseList: func(*testing.T) string { return "[]" },
			baseRun:  func(*testing.T) string { return `{"testResults":[]}` },
			want:     "bug fix without a new test",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, _ := judge(t, fixture{
				bugFix: true, baseFiles: vitestBase, headFiles: tc.head,
				headRun: tc.headRun(t), baseRun: tc.baseRun(t), baseList: tc.baseList(t),
			})
			fs := findingsOf(out.Result.Findings, "AP-TEST-006")
			if tc.want == "" {
				if len(fs) > 0 {
					t.Fatalf("want no AP-TEST-006 finding, got%s", describe(fs))
				}
				return
			}
			if len(fs) != 1 || !strings.Contains(fs[0].Message, tc.want) {
				t.Fatalf("want one AP-TEST-006 finding with %q, got%s", tc.want, describe(fs))
			}
		})
	}
}

// TestFailBeforeVitestNeedsBaseList: without `vitest list` output of the base
// the verdict cannot tell new tests from existing ones and must not guess.
func TestFailBeforeVitestNeedsBaseList(t *testing.T) {
	t.Parallel()
	repo := gittest.New(t)
	base := repo.CommitFiles("base", merge(sampleModule, vitestBase))
	head := repo.CommitFiles("head", vitestFixed)
	tmp := t.TempDir()
	write := func(name, content string) string {
		p := filepath.Join(tmp, name)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	headRun := vitestReport(t, headRoot, sumTest,
		vitestCase{title: "is defined", status: "passed"},
		vitestCase{ancestors: []string{"sum"}, title: "adds", status: "passed"})
	_, err := engine.Run(t.Context(), engine.Options{
		Command: "verdict", Dir: repo.Dir, Base: base, Head: head, BugFix: true,
		Now: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), Version: "test",
		TestJSON: []string{write("head.json", headRun)}, BaseTestJSON: []string{write("base.json", "")},
	})
	if err == nil || !strings.Contains(err.Error(), "--base-test-list") {
		t.Fatalf("want an error naming --base-test-list, got %v", err)
	}
}

// TestVitestFailuresAndShards: a failing Vitest test is an AP-TEST-008
// finding, and the reports of several shards form one run.
func TestVitestFailuresAndShards(t *testing.T) {
	t.Parallel()
	other := "web/tests/other.test.ts"
	head := map[string]string{
		"web/src/sum.ts": vitestFixed["web/src/sum.ts"],
		other:            "import { it, expect } from 'vitest'\n\nit('works', () => {\n  expect(1).toBe(1)\n})\n",
	}
	shard1 := vitestReport(t, headRoot, sumTest, vitestCase{title: "is defined", status: "passed"})
	shard2 := vitestReport(t, headRoot, other, vitestCase{title: "works", status: "failed"})
	repo := gittest.New(t)
	baseRev := repo.CommitFiles("base", merge(sampleModule, vitestBase))
	headRev := repo.CommitFiles("head", head)
	tmp := t.TempDir()
	var files []string
	for i, s := range []string{shard1, shard2} {
		p := filepath.Join(tmp, "head-"+string(rune('1'+i))+".json")
		if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
		files = append(files, p)
	}
	out, err := engine.Run(t.Context(), engine.Options{
		Command: "verdict", Dir: repo.Dir, Base: baseRev, Head: headRev,
		Now: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), Version: "test", TestJSON: files,
	})
	if err != nil {
		t.Fatal(err)
	}
	fs := findingsOf(out.Result.Findings, "AP-TEST-008")
	if len(fs) != 1 || !strings.Contains(fs[0].Message, "test works failed in "+other) {
		t.Fatalf("want one AP-TEST-008 finding for %s, got%s", other, describe(fs))
	}
	if out.Evidence.Tests == nil || out.Evidence.Tests.Passed != 1 || out.Evidence.Tests.Failed != 1 {
		t.Fatalf("evidence tests = %+v, want 1 passed and 1 failed across both shards", out.Evidence.Tests)
	}
}
