package engine_test

import (
	"strings"
	"testing"
)

// moveCalc moves pkg/calc to pkg/sum, with the test file at head given.
func moveCalc(test string) fixture {
	return fixture{
		baseFiles: map[string]string{"pkg/calc/calc_test.go": calcTestTwo},
		headFiles: map[string]string{
			"pkg/calc/calc.go":      "",
			"pkg/calc/calc_test.go": "",
			"pkg/sum/calc.go":       strings.Replace(sampleModule["pkg/calc/calc.go"], "package calc", "package sum", 1),
			"pkg/sum/calc_test.go":  strings.Replace(test, "package calc", "package sum", 1),
		},
	}
}

// TestMovedTestsAreComparedWithTheirNewCopy checks that a test whose file
// moved to another package with its code is not reported as removed, and
// that its assertions are still compared with the copy it moved to.
func TestMovedTestsAreComparedWithTheirNewCopy(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		test  string
		want  map[string]int
		check string
	}{
		{"moved as is", calcTestTwo, map[string]int{"AP-TEST-001": 0, "AP-TEST-002": 0}, ""},
		{"moved with an assertion dropped", calcTest, map[string]int{"AP-TEST-001": 0, "AP-TEST-002": 1}, "assertion removed in TestAdd"},
		{"moved and renamed", strings.Replace(calcTestTwo, "TestAdd", "TestPlus", 1), map[string]int{"AP-TEST-001": 1}, "test TestAdd removed or renamed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, _ := judge(t, moveCalc(tc.test))
			for rule, n := range tc.want {
				if got := findingsOf(out.Result.Findings, rule); len(got) != n {
					t.Errorf("%s: %d findings, want %d:%s", rule, len(got), n, describe(out.Result.Findings))
				}
			}
			if tc.check != "" && !strings.Contains(describe(out.Result.Findings), tc.check) {
				t.Errorf("no finding says %q:%s", tc.check, describe(out.Result.Findings))
			}
		})
	}
}
