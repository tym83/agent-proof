package persona

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/tym83/agent-proof/internal/schema"
)

// Brief is a persona brief (schemas/persona.v1.json).
type Brief struct {
	APIVersion   string         `json:"apiVersion"`
	Kind         string         `json:"kind"`
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	JobStory     string         `json:"jobStory"`
	PriorTools   []string       `json:"priorTools"`
	Skills       map[string]int `json:"skills"`
	Device       Device         `json:"device"`
	ReadingStyle string         `json:"readingStyle"`
	// Accessibility lists mechanically simulated constraints.
	Accessibility   []string `json:"accessibility"`
	AttentionBudget struct {
		Steps   int `json:"steps"`
		Minutes int `json:"minutes,omitempty"`
	} `json:"attentionBudget"`
	IrritationThreshold int `json:"irritationThreshold"`
	Language            struct {
		Primary string `json:"primary"`
		English string `json:"english"`
	} `json:"language"`
	NeverDoes []string `json:"neverDoes,omitempty"`
	Context   string   `json:"context,omitempty"`
}

// Device is where the persona reads the site.
type Device struct {
	Type     string  `json:"type"`
	Viewport string  `json:"viewport"`
	Zoom     float64 `json:"zoom,omitempty"`
	Network  string  `json:"network,omitempty"`
	Input    string  `json:"input,omitempty"`
}

// loadWebResult returns the failed tests of a web-result.json as
// "<rule> <route>" keys. An empty path returns an empty map.
func loadWebResult(path string) (map[string]bool, error) {
	failed := map[string]bool{}
	if path == "" {
		return failed, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read site check result: %w", err)
	}
	if err := schema.ValidateJSON(schema.WebResult, data); err != nil {
		if ve, ok := errors.AsType[*schema.ValidationError](err); ok {
			return nil, fmt.Errorf("site check result %s %w", path, ve)
		}
		return nil, fmt.Errorf("site check result %s: %w", path, err)
	}
	var doc struct {
		Results []struct {
			Rule   string `json:"rule"`
			Route  string `json:"route"`
			Status string `json:"status"`
		} `json:"results"`
	}
	// Lenient decode: only three fields of each result matter here.
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("site check result %s: %w", path, err)
	}
	for _, r := range doc.Results {
		if r.Status == "fail" {
			failed[r.Rule+" "+r.Route] = true
		}
	}
	return failed, nil
}
