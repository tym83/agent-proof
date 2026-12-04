package finding

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Format is an output format of the CLI.
type Format string

// Output formats.
const (
	Text   Format = "text"
	JSON   Format = "json"
	GitHub Format = "github"
)

// ParseFormat accepts text, json or github.
func ParseFormat(s string) (Format, error) {
	switch f := Format(s); f {
	case Text, JSON, GitHub:
		return f, nil
	default:
		return "", fmt.Errorf("unknown output format %q (want text, json or github)", s)
	}
}

// Result is the outcome of one run: the findings and enough context to
// approve or reproduce them.
type Result struct {
	Version  string    `json:"version"`
	Command  string    `json:"command"`
	Base     string    `json:"base"`
	Head     string    `json:"head"`
	Findings []Finding `json:"findings"`
	Counts   Counts    `json:"counts"`
	// Verdict is "pass" when no finding blocks, otherwise "fail".
	Verdict string `json:"verdict"`
	// Reproduce is the command line that repeats this run.
	Reproduce string `json:"reproduce"`
	// Advisory is set by the verdict under an advisory policy: the findings
	// and the verdict are the same, but nothing blocks, so GitHub
	// annotations are warnings and the run exits 0.
	Advisory bool `json:"advisory,omitempty"`
}

// AdvisoryLine opens every output of an advisory verdict.
const AdvisoryLine = "advisory mode: findings do not block"

// NewResult fills the counts and the verdict.
func NewResult(version, command, base, head string, fs []Finding, reproduce string) Result {
	if fs == nil {
		fs = []Finding{}
	}
	c := Count(fs)
	verdict := "pass"
	if c.Blocking > 0 {
		verdict = "fail"
	}
	return Result{
		Version: version, Command: command, Base: base, Head: head, Findings: fs,
		Counts: c, Verdict: verdict, Reproduce: reproduce,
	}
}

// Write prints the result in the given format.
func Write(w io.Writer, format Format, r Result) error {
	var err error
	switch format {
	case JSON:
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		err = enc.Encode(r)
	case GitHub:
		_, err = io.WriteString(w, github(r))
	default:
		_, err = io.WriteString(w, text(r))
	}
	if err != nil {
		return fmt.Errorf("write %s output: %w", format, err)
	}
	return nil
}

const indent = "               "

func text(r Result) string {
	var b strings.Builder
	for _, f := range r.Findings {
		msg := f.Message
		if f.Severity == Warning {
			msg = "warning: " + msg
		}
		head := fmt.Sprintf("%-13s  ", f.Rule)
		if loc := f.Location(); loc != "" {
			head += loc + "  "
		}
		b.WriteString(head + msg + "\n")
		if f.Was != "" {
			b.WriteString(indent + "was: " + f.Was + "\n")
		}
		if f.Fix != "" {
			b.WriteString(indent + "fix: " + f.Fix + "\n")
		}
		if f.Approval != nil {
			b.WriteString(indent + "approved by " + approverName(*f.Approval) + " via " + f.Approval.Via + "\n")
		}
		b.WriteString(indent + "id: " + f.ID + "\n")
	}
	b.WriteString(summary(r))
	return b.String()
}

func summary(r Result) string {
	var b strings.Builder
	if r.Advisory {
		b.WriteString(AdvisoryLine + ".\n")
	}
	c := r.Counts
	if c.Errors == 0 && c.Warnings == 0 {
		b.WriteString("No findings.\n")
	} else {
		fmt.Fprintf(&b, "%d blocking, %d approved, %s.\n", c.Blocking, c.Approved, plural(c.Warnings, "warning"))
	}
	if ids := blockingIDs(r.Findings); len(ids) > 0 {
		fmt.Fprintf(&b, "Approval: an approver's review on commit %s whose body contains\n  agent-proof approve %s\nclears the blocking findings; a new push needs a new review.\n",
			short(r.Head), strings.Join(ids, " "))
	}
	if r.Reproduce != "" {
		b.WriteString("Reproduce: " + r.Reproduce + "\n")
	}
	return b.String()
}

func github(r Result) string {
	var b strings.Builder
	for _, f := range r.Findings {
		level := "error"
		switch {
		case f.Approval != nil:
			level = "notice"
		case f.Severity == Warning, r.Advisory:
			level = "warning"
		}
		var props []string
		if f.File != "" {
			props = append(props, "file="+escapeProperty(f.File))
			if f.Line > 0 {
				props = append(props, fmt.Sprintf("line=%d", f.Line))
			}
		}
		props = append(props, "title="+escapeProperty(f.Rule+" "+f.ID))
		msg := f.Message
		if f.Was != "" {
			msg += "\nwas: " + f.Was
		}
		if f.Fix != "" {
			msg += "\nfix: " + f.Fix
		}
		if f.Approval != nil {
			msg += "\napproved by " + approverName(*f.Approval) + " via " + f.Approval.Via
		}
		fmt.Fprintf(&b, "::%s %s::%s\n", level, strings.Join(props, ","), escapeData(msg))
	}
	b.WriteString(summary(r))
	return b.String()
}

// escapeData and escapeProperty follow the GitHub Actions workflow command
// encoding, so messages with newlines, colons or commas survive.
func escapeData(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(s)
}

func escapeProperty(s string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A", ":", "%3A", ",", "%2C").Replace(s)
}

func blockingIDs(fs []Finding) []string {
	var ids []string
	for _, f := range fs {
		if f.Blocking() {
			ids = append(ids, f.ID)
		}
	}
	return ids
}

func approverName(a Approval) string {
	if a.Login != "" {
		return "@" + a.Login
	}
	return fmt.Sprintf("user %d", a.By)
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}
