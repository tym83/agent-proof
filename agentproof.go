// Package agentproof holds the files that the agent-proof CLI embeds: the
// release version, the rule registry and the JSON Schemas of its public formats.
package agentproof

import (
	"embed"
	"strings"
)

//go:embed VERSION
var version string

// RulesYAML is the rule registry, rules.yaml at the repository root.
//
//go:embed rules.yaml
var RulesYAML []byte

// Schemas holds schemas/*.json, keyed by file name under "schemas/".
//
//go:embed schemas/*.json
var Schemas embed.FS

// Version returns the release version stamped in the VERSION file.
func Version() string { return strings.TrimSpace(version) }
