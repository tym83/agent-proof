package persona

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// WriteJSON prints the result as indented JSON.
func WriteJSON(w io.Writer, r *Result) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return fmt.Errorf("write persona check result: %w", err)
	}
	return nil
}

// WriteText prints the result for a person: rejected reports first, then the
// confirmed findings, then the ones that still need runs.
func WriteText(w io.Writer, r *Result) error {
	var b strings.Builder
	fmt.Fprintf(&b, "Checked %d persona reports in %s: %d valid, %d rejected.\n", r.Reports, r.Dir, r.Valid, len(r.Rejected))
	if len(r.Rejected) > 0 {
		fmt.Fprintf(&b, "\nRejected reports (%s); their findings are not counted:\n", RuleReport)
		for _, rej := range r.Rejected {
			fmt.Fprintf(&b, "  %s\n", rej.Path)
			for _, p := range rej.Problems {
				fmt.Fprintf(&b, "    - %s\n", p)
			}
		}
	}
	if len(r.Verdicts) > 0 {
		counts := map[string]int{}
		for _, v := range r.Verdicts {
			counts[v.Verdict]++
		}
		fmt.Fprintf(&b, "\nVerdicts: %d succeeded, %d gave up, %d blocked.\n", counts[Succeeded], counts[GaveUp], counts[Blocked])
	}
	confirmed := r.Confirmed()
	fmt.Fprintf(&b, "\nConfirmed findings (%s): %d\n", RuleConfirm, len(confirmed))
	for _, g := range confirmed {
		writeGroup(&b, g)
	}
	if n := len(r.Groups) - len(confirmed); n > 0 {
		fmt.Fprintf(&b, "\nNot confirmed yet: %d\n", n)
		for _, g := range r.Groups {
			if !g.Confirmed {
				writeGroup(&b, g)
			}
		}
	}
	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("write persona check result: %w", err)
	}
	return nil
}

func writeGroup(b *strings.Builder, g Group) {
	fmt.Fprintf(b, "  [%s] %s: %s\n", g.Severity, g.Persona, g.Title)
	fmt.Fprintf(b, "    %s at %s, %s\n", g.Category, g.URL, g.Target)
	fmt.Fprintf(b, "    %s; runs: %s\n", g.Why, strings.Join(g.Runs, ", "))
}
