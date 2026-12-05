// Package policy loads .agent-proof.yaml from a revision, adds the built-in
// gate files, answers which paths are gate files or excluded and which rules
// are disabled, and compares two policies to find weakenings.
package policy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/tym83/agent-proof/internal/schema"
)

// File is the policy file name at the repository root.
const File = ".agent-proof.yaml"

// APIVersion is the only supported config version.
const APIVersion = "agent-proof.dev/v1alpha1"

// Enforcement modes. Strict, the default, fails the verdict on blocking
// findings. Advisory reports the same findings without failing the job and
// does not expect a branch ruleset.
const (
	Strict   = "strict"
	Advisory = "advisory"
)

// DefaultPRChangedLines is the size limit when the config sets none.
const DefaultPRChangedLines = 400

// BuiltinGateFiles are gate files in every repository. Config can add
// patterns but cannot remove these.
var BuiltinGateFiles = []string{
	File,
	".agent-proof/**",
	".github/**",
	".claude/**",
	".codex/**",
	"AGENTS.md",
	"CLAUDE.md",
	"CODEOWNERS",
	"lefthook.yml",
	"lefthook.yaml",
	".lefthook.yml",
	"Makefile",
	"GNUmakefile",
	"*.mk",
	"Taskfile.yml",
	"Taskfile.yaml",
	"justfile",
	".golangci.yml",
	".golangci.yaml",
	".golangci.toml",
	".golangci.json",
	".go-arch-lint.yml",
	"vitest.config.*",
	"vitest.workspace.*",
	"vitest.setup.*",
	"jest.config.*",
	"playwright.config.*",
	"**/testutil/**",
	"**/testing/**",
	"**/testhelpers/**",
	"ct.yaml",
}

// Config is the parsed .agent-proof.yaml.
type Config struct {
	APIVersion string    `json:"apiVersion"`
	Kind       string    `json:"kind"`
	Languages  []string  `json:"languages,omitempty"`
	Approvers  []int64   `json:"approvers,omitempty"`
	Verify     Verify    `json:"verify,omitzero"`
	Gate       Gate      `json:"gate,omitzero"`
	GateFiles  []string  `json:"gateFiles,omitempty"`
	Exclude    []string  `json:"exclude,omitempty"`
	Limits     Limits    `json:"limits,omitzero"`
	Disable    []Disable `json:"disable,omitempty"`
	// Enforcement is strict or advisory; empty means strict.
	Enforcement string     `json:"enforcement,omitempty"`
	Graduation  Graduation `json:"graduation,omitzero"`
}

// Graduation says when an advisory repository may switch to strict.
type Graduation struct {
	// MaxBacklog is the most findings in existing code that may remain;
	// nil means 0.
	MaxBacklog *int `json:"maxBacklog,omitempty"`
}

// MaxBacklog returns the graduation threshold, 0 when the config sets none.
func (c Config) MaxBacklog() int {
	if c.Graduation.MaxBacklog == nil {
		return 0
	}
	return *c.Graduation.MaxBacklog
}

// Verify names the repository's own verification command.
type Verify struct {
	Command string `json:"command,omitempty"`
}

// Gate configures the local Stop hook.
type Gate struct {
	VerifyOnStop *VerifyOnStop `json:"verifyOnStop,omitempty"`
}

// VerifyOnStop makes the Stop hook run verify.command within Timeout seconds.
type VerifyOnStop struct {
	Timeout int `json:"timeout"`
}

// Limits holds numeric limits.
type Limits struct {
	PRChangedLines int `json:"prChangedLines,omitempty"`
}

// Disable switches one rule off until a date.
type Disable struct {
	Rule   string `json:"rule"`
	Owner  string `json:"owner"`
	Until  string `json:"until"`
	Reason string `json:"reason"`
}

// Source says where a policy came from.
type Source struct {
	// Rev is the revision the file was read from.
	Rev string `json:"rev"`
	// Builtin is true when the revision has no .agent-proof.yaml and the
	// built-in defaults apply.
	Builtin bool `json:"builtin"`
}

// Policy is a loaded config with its compiled patterns and flaky-test list.
type Policy struct {
	Config Config
	Source Source
	Flaky  []FlakyTest

	gate    globSet
	exclude globSet
}

// Reader reads a file at the policy's revision. ok is false when the file
// does not exist.
type Reader func(path string) (data []byte, ok bool, err error)

// Parse validates .agent-proof.yaml against its schema and decodes it.
func Parse(data []byte) (Config, error) {
	js, err := schema.ValidateYAML(schema.Config, data)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", File, err)
	}
	var c Config
	dec := json.NewDecoder(bytes.NewReader(js))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", File, err)
	}
	return c, nil
}

// Load reads the policy and the flaky-test list at rev. Without a policy file
// the built-in defaults apply.
func Load(read Reader, rev string) (*Policy, error) {
	data, ok, err := read(File)
	if err != nil {
		return nil, fmt.Errorf("read %s at %s: %w", File, rev, err)
	}
	cfg := Config{APIVersion: APIVersion, Kind: "Project"}
	if ok {
		if cfg, err = Parse(data); err != nil {
			return nil, fmt.Errorf("policy at %s: %w", rev, err)
		}
	}
	p, err := New(cfg, Source{Rev: rev, Builtin: !ok})
	if err != nil {
		return nil, err
	}
	flaky, err := loadFlaky(read)
	if err != nil {
		return nil, fmt.Errorf("policy at %s: %w", rev, err)
	}
	p.Flaky = flaky
	return p, nil
}

// New compiles the patterns of a config.
func New(cfg Config, src Source) (*Policy, error) {
	gate, err := compileGlobs(append(append([]string{}, BuiltinGateFiles...), cfg.GateFiles...))
	if err != nil {
		return nil, fmt.Errorf("gateFiles: %w", err)
	}
	exclude, err := compileGlobs(cfg.Exclude)
	if err != nil {
		return nil, fmt.Errorf("exclude: %w", err)
	}
	return &Policy{Config: cfg, Source: src, gate: gate, exclude: exclude}, nil
}

// GateFile returns the pattern that makes path a gate file.
func (p *Policy) GateFile(path string) (string, bool) { return p.gate.match(path) }

// Excluded reports whether path is left out of size and coverage counting.
func (p *Policy) Excluded(path string) bool {
	_, ok := p.exclude.match(path)
	return ok
}

// PRChangedLines returns the effective size limit.
func (p *Policy) PRChangedLines() int {
	if p.Config.Limits.PRChangedLines > 0 {
		return p.Config.Limits.PRChangedLines
	}
	return DefaultPRChangedLines
}

// Disabled returns the active disable entry for a rule. An entry is active
// through the end of its until date (UTC); expired entries are ignored.
func (p *Policy) Disabled(rule string, now time.Time) (Disable, bool) {
	for _, d := range p.Config.Disable {
		if d.Rule == rule && !expired(d.Until, now) {
			return d, true
		}
	}
	return Disable{}, false
}

// Expired returns the disable entries whose date has passed, so a run can
// say that they no longer apply.
func (p *Policy) Expired(now time.Time) []Disable {
	var out []Disable
	for _, d := range p.Config.Disable {
		if expired(d.Until, now) {
			out = append(out, d)
		}
	}
	return out
}

// Enforcement returns the effective enforcement mode, strict or advisory.
func (p *Policy) Enforcement() string { return p.Config.EnforcementMode() }

// Advisory reports whether findings are reported without failing the verdict.
func (p *Policy) Advisory() bool { return p.Enforcement() == Advisory }

// EnforcementMode returns the enforcement mode of the config, strict when the
// field is not set.
func (c Config) EnforcementMode() string {
	if c.Enforcement == "" {
		return Strict
	}
	return c.Enforcement
}

// HasLanguage reports whether the config lists a language.
func (p *Policy) HasLanguage(lang string) bool {
	return slices.Contains(p.Config.Languages, lang)
}

// Approver reports whether a GitHub user ID may approve findings.
func (p *Policy) Approver(id int64) bool {
	return slices.Contains(p.Config.Approvers, id)
}

func expired(until string, now time.Time) bool {
	day, err := time.Parse(time.DateOnly, until)
	if err != nil {
		return true
	}
	return !now.UTC().Before(day.Add(24 * time.Hour))
}
