package rules_test

import (
	"strings"
	"testing"

	agentproof "github.com/tym83/agent-proof"
	"github.com/tym83/agent-proof/internal/rules"
)

// TestEmbeddedRegistry checks the registry this binary ships.
func TestEmbeddedRegistry(t *testing.T) {
	t.Parallel()
	reg, err := rules.Parse(agentproof.RulesYAML)
	if err != nil {
		t.Fatal(err)
	}
	if problems := reg.Validate(); len(problems) > 0 {
		t.Errorf("registry problems:\n%s", strings.Join(problems, "\n"))
	}
	r, ok := reg.Find("ap-test-002")
	if !ok {
		t.Fatal("AP-TEST-002 not found")
	}
	if text := rules.Explain(r); !strings.Contains(text, "AP-TEST-002") {
		t.Errorf("Explain: %s", text)
	}
	if _, err := rules.Parse([]byte("apiVersion: agent-proof.dev/v1alpha1\nkind: RuleRegistry\nrules: []\nextra: 1\n")); err == nil {
		t.Error("unknown top-level key accepted")
	}
	v, ok := reg.Find("v-01")
	if !ok {
		t.Fatal("V-01 not found")
	}
	if text := rules.Explain(v); !strings.Contains(text, "section 9, defect, layer ci") {
		t.Errorf("Explain of a classed rule: %s", text)
	}
}

func TestValidateClass(t *testing.T) {
	t.Parallel()
	reg := &rules.Registry{APIVersion: "agent-proof.dev/v1alpha1", Kind: "RuleRegistry", Rules: []rules.Rule{
		{ID: "V-90", Title: "t", Section: 9, Class: "convention", Layer: "ci", Check: "c", Status: "measured", Incident: "i", Explain: "e"},
		{ID: "V-91", Title: "t", Section: 9, Class: "taste", Layer: "ci", Check: "c", Status: "measured", Incident: "i", Explain: "e"},
		{ID: "V-92", Title: "t", Section: 10, Layer: "ci", Check: "c", Status: "measured", Incident: "i", Explain: "e"},
	}}
	got := strings.Join(reg.Validate(), "\n")
	for _, want := range []string{"V-91: unknown class taste", "V-92: section must be 1 to 9"} {
		if !strings.Contains(got, want) {
			t.Errorf("Validate: want %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "V-90") {
		t.Errorf("Validate rejected a valid classed rule:\n%s", got)
	}
}
