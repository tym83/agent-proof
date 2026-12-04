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
