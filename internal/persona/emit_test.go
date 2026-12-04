package persona_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tym83/agent-proof/internal/persona"
)

func confirmedGroup() persona.Group {
	g := persona.Group{
		Persona: "novice-student", Title: "The profession page does not say where to start", Severity: "major",
		Category: "navigation", URL: "https://damn.academy/#/profession/devops", Target: "link 'Start the first lesson'",
		Expected: "A visible 'Start the first lesson' action at the top of the route.", Runs: []string{"r1", "r2", "r3"},
		Confirmed: true, Why: "reproduced in 3 runs", Reproduction: []string{"Open the profession page", "Look for the start"},
	}
	g.Key = persona.Key(g.Persona, persona.Finding{URL: g.URL, Category: g.Category, Target: g.Target})
	return g
}

func TestTestSource(t *testing.T) {
	t.Parallel()
	src := persona.TestSource(confirmedGroup())
	for _, want := range []string{
		"test.fixme(",
		"Why test.fixme: this file is the one placeholder agent-proof allows",
		`await page.goto("https://damn.academy/#/profession/devops");`,
		`page.getByRole("link", { name: "Start the first lesson" })`,
		"//   1. Open the profession page",
		"// Assert the expected behaviour: A visible 'Start the first lesson' action",
		"// Confirmed by: reproduced in 3 runs",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("test source lacks %q:\n%s", want, src)
		}
	}

	// A target that is not "role 'name'" stays a comment, and quotes in the
	// title cannot break out of the string literal.
	g := confirmedGroup()
	g.Target, g.Title = "page", `Says "hi"`+"\n"+`); process.exit(1); ("`
	src = persona.TestSource(g)
	if strings.Contains(src, "getByRole") || !strings.Contains(src, "// Element: page") {
		t.Errorf("free-text target must stay a comment:\n%s", src)
	}
	if !strings.Contains(src, `\"hi\"\n); process.exit(1); (\"`) {
		t.Errorf("title must be a quoted string literal:\n%s", src)
	}
}

func TestEmit(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "tests")
	unconfirmed := confirmedGroup()
	unconfirmed.Confirmed, unconfirmed.Key = false, "other"
	written, err := persona.Emit(dir, []persona.Group{confirmedGroup(), unconfirmed})
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 1 {
		t.Fatalf("want one file for one confirmed group, got %v", written)
	}
	name := filepath.Base(written[0])
	if !strings.HasPrefix(name, "novice-student-the-profession-page-does-not-say-where-") || !strings.HasSuffix(name, ".spec.ts") {
		t.Errorf("file name %q", name)
	}
	if name != persona.FileName(confirmedGroup()) {
		t.Errorf("file name is not stable: %q vs %q", name, persona.FileName(confirmedGroup()))
	}
	if _, err := os.Stat(written[0]); err != nil {
		t.Error(err)
	}
}
