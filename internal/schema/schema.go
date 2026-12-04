// Package schema validates documents against the JSON Schemas in schemas/.
package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
	"sigs.k8s.io/yaml"

	agentproof "github.com/tym83/agent-proof"
)

// Schema file names in schemas/.
const (
	Config           = "config.v1alpha1.json"
	AcceptanceReport = "acceptance-report.v1.json"
	Finding          = "finding.v1.json"
	Evidence         = "evidence.v1.json"
	Persona          = "persona.v1.json"
	PersonaReport    = "persona-report.v1.json"
	WebResult        = "web-result.v1.json"
)

var (
	compileOnce sync.Once
	compiled    map[string]*jsonschema.Schema
	errCompile  error
)

// ValidationError lists every way a document breaks its schema.
type ValidationError struct {
	Schema   string
	Problems []string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("does not match %s: %s", e.Schema, strings.Join(e.Problems, "; "))
}

// ValidateYAML parses YAML (or JSON) and validates it against the named
// schema. On success it returns the document as JSON, ready for strict
// decoding into a Go type.
func ValidateYAML(name string, doc []byte) ([]byte, error) {
	js, err := yaml.YAMLToJSON(doc)
	if err != nil {
		return nil, fmt.Errorf("parse YAML: %w", err)
	}
	if err := ValidateJSON(name, js); err != nil {
		return nil, err
	}
	return js, nil
}

// ValidateJSON validates a JSON document against the named schema. A document
// that does not match returns *ValidationError.
func ValidateJSON(name string, doc []byte) error {
	schemas, err := load()
	if err != nil {
		return err
	}
	s, ok := schemas[name]
	if !ok {
		return fmt.Errorf("unknown schema %q", name)
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(doc))
	if err != nil {
		return fmt.Errorf("parse JSON: %w", err)
	}
	err = s.Validate(inst)
	if err == nil {
		return nil
	}
	ve, ok := errors.AsType[*jsonschema.ValidationError](err)
	if !ok {
		return fmt.Errorf("validate against %s: %w", name, err)
	}
	return &ValidationError{Schema: name, Problems: problems(ve)}
}

// problems flattens a validation error into one line per failed keyword,
// each prefixed with the JSON pointer of the offending value. It reads the
// leaves of the error tree: the library's basic output stops at keywords such
// as allOf and says only "validation failed", which leaves the author to
// guess that a conditional field is missing.
func problems(ve *jsonschema.ValidationError) []string {
	var out []string
	seen := map[string]bool{}
	var walk func(e *jsonschema.ValidationError)
	walk = func(e *jsonschema.ValidationError) {
		if len(e.Causes) > 0 {
			for _, c := range e.Causes {
				walk(c)
			}
			return
		}
		line := "/" + strings.Join(e.InstanceLocation, "/") + ": " + e.ErrorKind.LocalizedString(english)
		if !seen[line] {
			seen[line] = true
			out = append(out, line)
		}
	}
	walk(ve)
	return out
}

var english = message.NewPrinter(language.English)

func load() (map[string]*jsonschema.Schema, error) {
	compileOnce.Do(func() {
		compiled, errCompile = compileAll()
	})
	return compiled, errCompile
}

func compileAll() (map[string]*jsonschema.Schema, error) {
	entries, err := fs.ReadDir(agentproof.Schemas, "schemas")
	if err != nil {
		return nil, fmt.Errorf("read embedded schemas: %w", err)
	}
	c := jsonschema.NewCompiler()
	ids := map[string]string{}
	for _, e := range entries {
		data, err := fs.ReadFile(agentproof.Schemas, "schemas/"+e.Name())
		if err != nil {
			return nil, fmt.Errorf("read schema %s: %w", e.Name(), err)
		}
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("parse schema %s: %w", e.Name(), err)
		}
		id := schemaID(data, e.Name())
		if err := c.AddResource(id, doc); err != nil {
			return nil, fmt.Errorf("add schema %s: %w", e.Name(), err)
		}
		ids[e.Name()] = id
	}
	out := map[string]*jsonschema.Schema{}
	for name, id := range ids {
		s, err := c.Compile(id)
		if err != nil {
			return nil, fmt.Errorf("compile schema %s: %w", name, err)
		}
		out[name] = s
	}
	return out, nil
}

// schemaID returns the $id of a schema, so references between schemas
// resolve by their published URLs.
func schemaID(data []byte, name string) string {
	var head struct {
		ID string `json:"$id"`
	}
	if err := json.Unmarshal(data, &head); err == nil && head.ID != "" {
		return head.ID
	}
	return "https://github.com/tym83/agent-proof/schemas/" + name
}
