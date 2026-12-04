package policy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"sigs.k8s.io/yaml"
)

// FlakyFile lists known flaky tests. It is a gate file, so only an approved
// change can add to it.
const FlakyFile = ".agent-proof/flaky.yaml"

// FlakyTest is one entry of the flaky list. Test is a test name as it appears
// in the code (TestName or TestName/subtest), optionally prefixed with its
// package directory and a dot.
type FlakyTest struct {
	Test  string `json:"test"`
	Issue string `json:"issue"`
	Until string `json:"until"`
}

func loadFlaky(read Reader) ([]FlakyTest, error) {
	data, ok, err := read(FlakyFile)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", FlakyFile, err)
	}
	if !ok {
		return nil, nil
	}
	js, err := yaml.YAMLToJSON(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", FlakyFile, err)
	}
	var doc struct {
		Tests []FlakyTest `json:"tests"`
	}
	dec := json.NewDecoder(bytes.NewReader(js))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", FlakyFile, err)
	}
	for i, t := range doc.Tests {
		if t.Test == "" || t.Issue == "" {
			return nil, fmt.Errorf("%s: tests[%d] needs test and issue", FlakyFile, i)
		}
		if _, err := time.Parse(time.DateOnly, t.Until); err != nil {
			return nil, fmt.Errorf("%s: tests[%d].until %q is not a date (YYYY-MM-DD)", FlakyFile, i, t.Until)
		}
	}
	return doc.Tests, nil
}

// IsFlaky reports whether a test is on the flaky list and its entry has not
// expired. name is the test name; dir is its package directory.
func (p *Policy) IsFlaky(dir, name string, now time.Time) bool {
	for _, f := range p.Flaky {
		if expired(f.Until, now) {
			continue
		}
		want := f.Test
		if d, n, ok := strings.Cut(f.Test, "."); ok && strings.HasPrefix(n, "Test") {
			if d != dir {
				continue
			}
			want = n
		}
		if want == name || strings.HasPrefix(name, want+"/") {
			return true
		}
	}
	return false
}
