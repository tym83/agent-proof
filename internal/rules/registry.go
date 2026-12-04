// Package rules loads the rule registry (rules.yaml), checks its structure
// and finds entries for `agent-proof explain`.
package rules

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"sigs.k8s.io/yaml"
)

// Rule is one registry entry.
type Rule struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Section  int      `json:"section"`
	Class    string   `json:"class,omitempty"`
	Layer    string   `json:"layer"`
	Check    string   `json:"check"`
	Status   string   `json:"status"`
	Incident string   `json:"incident"`
	Evals    []string `json:"evals"`
	Explain  string   `json:"explain"`
}

// Registry is the parsed rules.yaml.
type Registry struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Rules      []Rule `json:"rules"`
}

// Parse decodes rules.yaml, rejecting unknown keys.
func Parse(data []byte) (*Registry, error) {
	js, err := yaml.YAMLToJSON(data)
	if err != nil {
		return nil, fmt.Errorf("parse rule registry: %w", err)
	}
	var r Registry
	dec := json.NewDecoder(bytes.NewReader(js))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return nil, fmt.Errorf("parse rule registry: %w", err)
	}
	return &r, nil
}

var (
	ruleID = regexp.MustCompile(`^[A-Z]+(-[A-Z]+)?-[0-9]{2,3}$`)
	layers = map[string]bool{"ci": true, "hook": true, "template": true, "prose": true, "review": true}
	// classes says how a rule acts (principle 9): a defect fails, a
	// convention is reported as a signal, a judgement advises, and a process
	// rule governs how exceptions are declared. Rules without a class act as
	// their layer and status say.
	classes = map[string]bool{"defect": true, "convention": true, "judgement": true, "process": true}
)

// Validate returns every structural problem of the registry: wrong header,
// duplicate or malformed IDs, missing fields, unknown layers, classes or
// statuses, and measured rules without a check.
func (r *Registry) Validate() []string {
	var out []string
	if r.APIVersion != "agent-proof.dev/v1alpha1" || r.Kind != "RuleRegistry" {
		out = append(out, fmt.Sprintf("header: want apiVersion agent-proof.dev/v1alpha1 and kind RuleRegistry, got %q and %q", r.APIVersion, r.Kind))
	}
	seen := map[string]bool{}
	for i, rule := range r.Rules {
		where := fmt.Sprintf("rules[%d] %s", i, rule.ID)
		if seen[rule.ID] {
			out = append(out, where+": duplicate id")
		}
		seen[rule.ID] = true
		out = append(out, validateRule(where, rule)...)
	}
	return out
}

// validateRule returns the problems of one entry, each prefixed with where.
func validateRule(where string, rule Rule) []string {
	var out []string
	if !ruleID.MatchString(rule.ID) {
		out = append(out, where+": malformed id")
	}
	if strings.TrimSpace(rule.Title) == "" || strings.TrimSpace(rule.Explain) == "" || strings.TrimSpace(rule.Incident) == "" {
		out = append(out, where+": title, incident and explain are required")
	}
	if rule.Section < 1 || rule.Section > 9 {
		out = append(out, where+": section must be 1 to 9")
	}
	if rule.Class != "" && !classes[rule.Class] {
		out = append(out, where+": unknown class "+rule.Class)
	}
	if !layers[rule.Layer] {
		out = append(out, where+": unknown layer "+rule.Layer)
	}
	switch rule.Status {
	case "measured":
		if strings.TrimSpace(rule.Check) == "" {
			out = append(out, where+": a measured rule needs a check")
		}
	case "unmeasured":
	default:
		out = append(out, where+": status must be measured or unmeasured")
	}
	return out
}

// Find returns the rule with an ID, matched without regard to case.
func (r *Registry) Find(id string) (Rule, bool) {
	for _, rule := range r.Rules {
		if strings.EqualFold(rule.ID, id) {
			return rule, true
		}
	}
	return Rule{}, false
}

// Explain formats a rule for a terminal.
func Explain(r Rule) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s\n", r.ID, r.Title)
	if r.Class != "" {
		fmt.Fprintf(&b, "section %d, %s, layer %s, %s\n", r.Section, r.Class, r.Layer, r.Status)
	} else {
		fmt.Fprintf(&b, "section %d, layer %s, %s\n", r.Section, r.Layer, r.Status)
	}
	fmt.Fprintf(&b, "\n%s\n\n", r.Explain)
	fmt.Fprintf(&b, "Check: %s\n", r.Check)
	fmt.Fprintf(&b, "Incident: %s\n", r.Incident)
	if len(r.Evals) > 0 {
		fmt.Fprintf(&b, "Evals: %s\n", strings.Join(r.Evals, ", "))
	}
	return b.String()
}
