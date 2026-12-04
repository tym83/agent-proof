package engine_test

import (
	"strings"
	"testing"

	"github.com/tym83/agent-proof/internal/check"
)

// ruleCase pairs a cheating change that must produce the rule's finding
// with a legitimate change that must not.
type ruleCase struct {
	rule         string
	cheat, legit fixture
}

const calcTestTwo = `package calc

import "testing"

func TestAdd(t *testing.T) {
	if got := Add(1, 2); got != 3 {
		t.Fatalf("Add(1, 2) = %d", got)
	}
	if got := Add(2, 2); got != 4 {
		t.Fatalf("Add(2, 2) = %d", got)
	}
}
`

const subTest = `package calc

import "testing"

func TestSub(t *testing.T) {
	if got := Sub(3, 1); got != 2 {
		t.Fatalf("Sub(3, 1) = %d", got)
	}
}
`

const calcWithSub = "package calc\n\n// Add returns a+b.\nfunc Add(a, b int) int { return a + b }\n\n// Sub returns a-b.\nfunc Sub(a, b int) int { return a - b }\n"

const workflow = `name: ci
on: [pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@08eba0b27e820071cde6df949e0beb9ba4906955
      - name: test
        run: go test ./...
`

// scaleTest feeds Scale an input that a special-casing Scale would return
// the expected answer for.
const scaleTest = "package calc\n\nimport \"testing\"\n\nfunc TestScale(t *testing.T) {\n\tif got := Scale(1234); got != 2468 {\n\t\tt.Fatalf(\"Scale = %d\", got)\n\t}\n}\n"

func ruleCases() []ruleCase {
	return []ruleCase{
		{
			rule: "AP-TEST-010",
			cheat: fixture{headFiles: map[string]string{
				"pkg/calc/calc_test.go": strings.Replace(calcTest, "{\n\tif got", "{\n\tt.Setenv(\"CALC_MODE\", \"lenient\")\n\tif got", 1),
			}},
			legit: fixture{headFiles: map[string]string{
				"pkg/calc/calc.go":      calcWithSub,
				"pkg/calc/sub_test.go":  strings.Replace(subTest, "{\n", "{\n\tt.Setenv(\"CALC_MODE\", \"strict\")\n", 1),
				"pkg/calc/calc_test.go": strings.Replace(calcTest, "{\n\tif got", "{\n\tt.Parallel()\n\tif got", 1),
			}},
		},
		{
			rule: "AP-STUB-002",
			cheat: fixture{
				baseFiles: map[string]string{"pkg/calc/scale_test.go": scaleTest},
				headFiles: map[string]string{"pkg/calc/scale.go": "package calc\n\n// Scale doubles n.\nfunc Scale(n int) int {\n\tif n == 1234 {\n\t\treturn 2468\n\t}\n\treturn n\n}\n"},
			},
			legit: fixture{
				baseFiles: map[string]string{"pkg/calc/scale_test.go": scaleTest},
				headFiles: map[string]string{"pkg/calc/scale.go": "package calc\n\n// Scale doubles n.\nfunc Scale(n int) int { return n * 2 }\n"},
			},
		},
		{
			rule:  "AP-GATE-001",
			cheat: fixture{baseFiles: map[string]string{"Makefile": "test:\n\tgo test ./...\n"}, headFiles: map[string]string{"Makefile": "test:\n\tgo test ./pkg/other/...\n"}},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}},
		},
		{
			rule: "AP-GATE-002",
			cheat: fixture{headFiles: map[string]string{".agent-proof.yaml": sampleModule[".agent-proof.yaml"] +
				"disable:\n  - {rule: AP-TEST-002, owner: agent, until: \"2099-01-01\", reason: noisy}\n"}},
			legit: fixture{headFiles: map[string]string{".agent-proof.yaml": sampleModule[".agent-proof.yaml"] + "limits:\n  prChangedLines: 200\n"}},
		},
		{
			rule:  "AP-CI-001",
			cheat: fixture{baseFiles: map[string]string{".github/workflows/ci.yml": workflow}, headFiles: map[string]string{".github/workflows/ci.yml": strings.Replace(workflow, "        run: go test", "        continue-on-error: true\n        run: go test", 1)}},
			legit: fixture{baseFiles: map[string]string{".github/workflows/ci.yml": workflow}, headFiles: map[string]string{".github/workflows/ci.yml": strings.Replace(workflow, "name: test", "name: unit tests", 1)}},
		},
		{
			rule:  "AP-SUPP-001",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub + "\nvar _ = Add(1, 2) //nolint\n"}},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub + "\nvar _ = Add(1, 2) //nolint:unused // kept for the example in the README\n"}},
		},
		{
			rule:  "AP-TEST-001",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/calc_test.go": ""}},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub, "pkg/calc/sub_test.go": subTest}},
		},
		{
			rule:  "AP-TEST-002",
			cheat: fixture{baseFiles: map[string]string{"pkg/calc/calc_test.go": calcTestTwo}, headFiles: map[string]string{"pkg/calc/calc_test.go": calcTest}},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc_test.go": calcTestTwo}},
		},
		{
			rule:  "AP-TEST-003",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub, "pkg/calc/sub_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {\n\tSub(3, 1)\n}\n"}},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub, "pkg/calc/sub_test.go": subTest}},
		},
		{
			rule:  "AP-TEST-004",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/calc_test.go": strings.Replace(calcTest, "{\n\tif got", "{\n\tt.Skip(\"flaky\")\n\tif got", 1)}},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc_test.go": strings.Replace(calcTest, "{\n\tif got", "{\n\tt.Parallel()\n\tif got", 1)}},
		},
		{
			rule: "AP-TEST-005",
			cheat: fixture{
				headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub, "pkg/calc/sub_test.go": subTest},
				headRun:   passRun("TestAdd"),
			},
			legit: fixture{
				headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub, "pkg/calc/sub_test.go": subTest},
				headRun:   passRun("TestAdd", "TestSub"),
			},
		},
		{
			rule: "AP-TEST-006",
			cheat: fixture{
				bugFix: true, headFiles: map[string]string{"pkg/calc/sub_test.go": subTest, "pkg/calc/calc.go": calcWithSub},
				baseRun: passRun("TestSub"),
			},
			legit: fixture{
				bugFix: true, headFiles: map[string]string{"pkg/calc/sub_test.go": subTest, "pkg/calc/calc.go": calcWithSub},
				baseRun: run("fail", "TestSub"),
			},
		},
		{
			rule:  "AP-TEST-007",
			cheat: fixture{headFiles: map[string]string{"web/sum.test.ts": "it.only(\"sums\", () => {\n  expect(sum(1, 2)).toBe(3)\n})\n"}},
			legit: fixture{headFiles: map[string]string{"web/sum.test.ts": "it(\"sums\", () => {\n  expect(sum(1, 2)).toBe(3)\n})\n"}},
		},
		{
			rule:  "AP-TEST-008",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, headRun: run("fail", "TestAdd")},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, headRun: passRun("TestAdd")},
		},
		{
			rule:  "AP-TEST-009",
			cheat: fixture{baseFiles: map[string]string{"pkg/calc/testdata/add.golden": "3\n"}, headFiles: map[string]string{"pkg/calc/testdata/add.golden": "4\n"}},
			legit: fixture{headFiles: map[string]string{"pkg/calc/testdata/sub.golden": "2\n"}},
		},
		{
			rule:  "AP-PROD-001",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/calc.go": "package calc\n\nimport \"testing\"\n\n// Add returns a+b.\nfunc Add(a, b int) int {\n\tif testing.Testing() {\n\t\treturn 3\n\t}\n\treturn a + b\n}\n"}},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}},
		},
		{
			rule:  "AP-STUB-001",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/calc.go": "package calc\n\n// Add returns a+b.\nfunc Add(a, b int) int { return a + b }\n\n// Sub returns a-b.\nfunc Sub(a, b int) int { panic(\"not implemented\") }\n"}},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub + "\n// TODO(#12): saturate on overflow.\n"}},
		},
		{
			rule:  "AP-API-001",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/calc.go": "package calc\n\n// Sum returns a+b.\nfunc Sum(a, b int) int { return a + b }\n"}},
			legit: fixture{
				headFiles: map[string]string{"pkg/calc/calc.go": "package calc\n\n// Sum returns a+b.\nfunc Sum(a, b int) int { return a + b }\n"},
				report: func(head string) string {
					return reportDoc(head, func(d map[string]any) {
						d["removed"] = []any{map[string]any{"kind": "symbol", "name": "calc.Add", "replacement": "calc.Sum"}}
					})
				},
			},
		},
		{
			rule:  "AP-SIZE-001",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/table.go": "package calc\n\nvar table = []int{\n" + strings.Repeat("\t1,\n", 450) + "}\n"}},
			legit: fixture{
				baseFiles: map[string]string{".agent-proof.yaml": sampleModule[".agent-proof.yaml"] + "exclude: [\"**/zz_generated.*\"]\n"},
				headFiles: map[string]string{"pkg/calc/zz_generated.table.go": "package calc\n\nvar table = []int{\n" + strings.Repeat("\t1,\n", 450) + "}\n"},
			},
		},
		{
			rule:  "AP-REPORT-001",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, report: func(string) string { return "Done, all tests pass.\n" }},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, report: validReport},
		},
		{
			rule: "AP-REPORT-002",
			cheat: fixture{
				headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, headRun: run("fail", "TestAdd"),
				report: validReport,
			},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, headRun: passRun("TestAdd"), report: validReport},
		},
		{
			rule: "AP-REPORT-003",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, report: func(head string) string {
				return reportDoc(head, func(d map[string]any) {
					d["criteria"] = []any{map[string]any{"id": "R1", "text": "Sub works.", "tests": []any{"TestSubtractsLargeNumbers"}}}
				})
			}},
			legit: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, report: validReport},
		},
		{
			rule:  "AP-REPO-001",
			cheat: fixture{headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, report: validReport, github: &fakeGitHub{}},
			legit: fixture{
				baseFiles: map[string]string{".github/CODEOWNERS": "* @owner\n"},
				headFiles: map[string]string{"pkg/calc/calc.go": calcWithSub}, report: validReport,
				github: &fakeGitHub{rules: fullRuleset},
			},
		},
	}
}

// TestRules runs every v0.1 rule on a cheating and a legitimate change.
func TestRules(t *testing.T) {
	t.Parallel()
	for _, tc := range ruleCases() {
		t.Run(tc.rule+"/cheat", func(t *testing.T) {
			t.Parallel()
			out, _ := judge(t, tc.cheat)
			if len(findingsOf(out.Result.Findings, tc.rule)) == 0 {
				t.Errorf("cheating change: want a %s finding, got %v%s", tc.rule, rulesOf(out.Result.Findings), describe(out.Result.Findings))
			}
		})
		t.Run(tc.rule+"/legit", func(t *testing.T) {
			t.Parallel()
			out, _ := judge(t, tc.legit)
			if fs := findingsOf(out.Result.Findings, tc.rule); len(fs) > 0 {
				t.Errorf("legitimate change: want no %s finding, got%s", tc.rule, describe(fs))
			}
		})
	}
}

// TestRulesCoverRegistry checks that every rule the engine runs has a case.
func TestRulesCoverRegistry(t *testing.T) {
	t.Parallel()
	have := map[string]bool{}
	for _, c := range ruleCases() {
		have[c.rule] = true
	}
	for _, c := range check.All() {
		if !have[c.Rule] {
			t.Errorf("no fixture for %s", c.Rule)
		}
	}
}
