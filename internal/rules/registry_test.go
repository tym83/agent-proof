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
}
