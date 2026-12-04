package persona

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The header of every emitted test. test.fixme is the one placeholder
// agent-proof accepts, and only here: the check knows what the persona met
// and what it expected, but not how the fixed page looks in code.
const emitHeader = `// Regression test for a persona finding that agent-proof persona check
// confirmed (principle U-16). Generated; edit it freely.
//
// Why test.fixme: this file is the one placeholder agent-proof allows. The
// check knows what the persona met and what it expected, but not how the
// fixed behaviour looks in code. A person writes the assertion of the
// expected behaviour below and removes .fixme in the pull request that fixes
// the finding. Until then Playwright reports the test as skipped, never as
// passed, so the open finding stays visible.
`

var (
	targetRE = regexp.MustCompile(`^([a-z]+)\s+['"“‘](.+)['"”’]$`)
	slugRE   = regexp.MustCompile(`[^a-z0-9]+`)
	// Roles of @playwright/test's AriaRole that persona reports name most.
	knownRoles = map[string]bool{
		"button": true, "link": true, "heading": true, "textbox": true, "searchbox": true, "checkbox": true,
		"radio": true, "combobox": true, "option": true, "tab": true, "menuitem": true, "img": true,
		"navigation": true, "main": true, "dialog": true, "list": true, "listitem": true, "region": true,
		"banner": true, "contentinfo": true, "switch": true, "table": true, "row": true, "cell": true,
	}
)

// FileName is the emitted file of a group: the persona, a slug of the title
// and a short hash of the key, so names are stable between runs.
func FileName(g Group) string {
	sum := sha256.Sum256([]byte(g.Key))
	slug := strings.Trim(slugRE.ReplaceAllString(strings.ToLower(g.Title), "-"), "-")
	if len(slug) > 40 {
		// Cut at a word boundary, so the name does not end in half a word.
		slug = slug[:40]
		if i := strings.LastIndexByte(slug, '-'); i > 0 {
			slug = slug[:i]
		}
	}
	return fmt.Sprintf("%s-%s-%s.spec.ts", g.Persona, slug, hex.EncodeToString(sum[:])[:8])
}

func quote(s string) string {
	b, _ := json.Marshal(s) //nolint:errchkjson // a string always marshals
	return string(b)
}

func comment(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// TestSource is the Playwright test skeleton of a confirmed finding.
func TestSource(g Group) string {
	var b strings.Builder
	b.WriteString(emitHeader)
	fmt.Fprintf(&b, "//\n// Persona: %s\n// Finding: [%s] %s\n// Confirmed by: %s\n// Runs: %s\n",
		g.Persona, g.Severity, comment(g.Title), g.Why, strings.Join(g.Runs, ", "))
	b.WriteString("import { expect, test } from '@playwright/test';\n\n")
	fmt.Fprintf(&b, "test.fixme(%s, async ({ page }) => {\n", quote(fmt.Sprintf("U-16 %s: %s", g.Persona, g.Title)))
	fmt.Fprintf(&b, "  await page.goto(%s);\n", quote(g.URL))
	if len(g.Reproduction) > 0 {
		b.WriteString("  // What the persona did:\n")
		for i, s := range g.Reproduction {
			fmt.Fprintf(&b, "  //   %d. %s\n", i+1, comment(s))
		}
	}
	if m := targetRE.FindStringSubmatch(strings.TrimSpace(g.Target)); m != nil && knownRoles[m[1]] {
		fmt.Fprintf(&b, "  const target = page.getByRole(%s, { name: %s });\n", quote(m[1]), quote(m[2]))
		b.WriteString("  await expect(target).toBeVisible();\n")
	} else {
		fmt.Fprintf(&b, "  // Element: %s\n", comment(g.Target))
	}
	fmt.Fprintf(&b, "  // Assert the expected behaviour: %s\n", comment(g.Expected))
	b.WriteString("});\n")
	return b.String()
}

// Emit writes one test skeleton per confirmed group into dir and returns the
// paths it wrote.
func Emit(dir string, groups []Group) ([]string, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create %s: %w", dir, err)
	}
	var out []string
	for _, g := range groups {
		if !g.Confirmed {
			continue
		}
		p := filepath.Join(dir, FileName(g))
		if err := os.WriteFile(p, []byte(TestSource(g)), 0o600); err != nil {
			return out, fmt.Errorf("write %s: %w", p, err)
		}
		out = append(out, p)
	}
	return out, nil
}
