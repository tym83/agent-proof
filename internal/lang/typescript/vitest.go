package typescript

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Test outcomes in the words of `go test -json`, so a Vitest run is judged
// by the same rules as a Go run.
const (
	Pass = "pass"
	Fail = "fail"
	Skip = "skip"
)

// NameSeparator joins the describe blocks and the title of a Vitest test,
// as `vitest list` prints the full name.
const NameSeparator = " > "

// VitestTest is the outcome of one test in a Vitest run.
type VitestTest struct {
	// Name is the full name: describe blocks and title joined by " > ".
	Name    string
	Outcome string
	// Output holds the failure messages.
	Output string
}

// VitestFile is one test file of a Vitest run. Failed without tests means
// the file did not load: an import error, a syntax error or a throw at the
// top level.
type VitestFile struct {
	// Path is the file path as Vitest reported it, usually absolute.
	Path    string
	Failed  bool
	Message string
	Tests   []VitestTest
}

type vitestReport struct {
	TestResults *[]struct {
		Name             string `json:"name"`
		Status           string `json:"status"`
		Message          string `json:"message"`
		AssertionResults []struct {
			AncestorTitles  []string `json:"ancestorTitles"`
			Title           string   `json:"title"`
			Status          string   `json:"status"`
			FailureMessages []string `json:"failureMessages"`
		} `json:"assertionResults"`
	} `json:"testResults"`
}

// ReadVitestReport parses the output of Vitest's json reporter. ok is false
// when data is not such a report, for example `go test -json` output.
func ReadVitestReport(data []byte) (files []VitestFile, ok bool, err error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, false, nil
	}
	var rep vitestReport
	if err := json.Unmarshal(trimmed, &rep); err != nil || rep.TestResults == nil {
		// test2json output is one object per line and does not parse as a
		// single value; a single object without testResults is not ours.
		return nil, false, nil //nolint:nilerr // not a Vitest report: the caller tries the next format
	}
	for _, r := range *rep.TestResults {
		if r.Name == "" {
			return nil, true, errors.New("vitest report: a test file without a name")
		}
		f := VitestFile{Path: r.Name, Failed: r.Status == "failed", Message: r.Message}
		for _, a := range r.AssertionResults {
			f.Tests = append(f.Tests, VitestTest{
				Name:    FullName(a.AncestorTitles, a.Title),
				Outcome: outcome(a.Status),
				Output:  strings.Join(a.FailureMessages, "\n"),
			})
		}
		files = append(files, f)
	}
	return files, true, nil
}

// FullName joins describe blocks and a title the way `vitest list` does.
func FullName(ancestors []string, title string) string {
	return strings.Join(append(append([]string{}, ancestors...), title), NameSeparator)
}

func outcome(status string) string {
	switch status {
	case "passed":
		return Pass
	case "failed":
		return Fail
	default: // skipped, pending, todo, disabled
		return Skip
	}
}

// ListedTest is one test that `vitest list --json` collected.
type ListedTest struct {
	Name string `json:"name"`
	File string `json:"file"`
}

// ReadVitestList parses the output of `vitest list --json`. Run it with
// --staticParse=false: the static parser keeps test.each titles as templates
// ("case %i") and names would not match the run.
func ReadVitestList(data []byte) ([]ListedTest, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, nil
	}
	var out []ListedTest
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("vitest list output: %w", err)
	}
	for _, t := range out {
		if t.File == "" || t.Name == "" {
			return nil, errors.New("vitest list output: an entry without a file or a name")
		}
	}
	return out, nil
}
