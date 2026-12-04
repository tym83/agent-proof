// Package kube lists the user-facing fields of Kubernetes and Helm schemas:
// the properties of a chart's values.schema.json and of every version of a
// CustomResourceDefinition.
package kube

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"sigs.k8s.io/yaml"
)

// IsValuesSchema reports whether path is a Helm chart's values schema.
func IsValuesSchema(p string) bool { return path.Base(p) == "values.schema.json" }

// IsManifest reports whether path may hold Kubernetes YAML.
func IsManifest(p string) bool {
	ext := path.Ext(p)
	return ext == ".yaml" || ext == ".yml"
}

// ValuesPaths returns the dotted paths of every property in a JSON Schema,
// with "[]" for array items: "image.tag", "ingress.hosts[].host".
func ValuesPaths(src []byte) ([]string, error) {
	var root map[string]any
	if err := json.Unmarshal(src, &root); err != nil {
		return nil, fmt.Errorf("parse values schema: %w", err)
	}
	set := map[string]bool{}
	walkSchema(root, "", set)
	return sorted(set), nil
}

// CRDField is one property path of one version of a CRD.
type CRDField struct {
	// CRD is the CRD's metadata.name, for example "packages.kubepkg.dev".
	CRD     string
	Version string
	// Path is the dotted property path, for example "spec.source.url".
	Path string
}

// String returns "<crd>/<version>:<path>".
func (f CRDField) String() string { return f.CRD + "/" + f.Version + ":" + f.Path }

var docSeparator = regexp.MustCompile(`(?m)^---\s*$`)

// CRDFields returns the fields of every CustomResourceDefinition in a
// multi-document YAML file. Documents that are not CRDs, and documents that
// do not parse (Helm templates, for example), are skipped.
func CRDFields(src []byte) []CRDField {
	if !bytes.Contains(src, []byte("CustomResourceDefinition")) {
		return nil
	}
	var out []CRDField
	for _, doc := range docSeparator.Split(string(src), -1) {
		var crd struct {
			Kind     string `json:"kind"`
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Spec struct {
				Versions []struct {
					Name   string `json:"name"`
					Schema struct {
						OpenAPIV3Schema map[string]any `json:"openAPIV3Schema"`
					} `json:"schema"`
				} `json:"versions"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal([]byte(doc), &crd); err != nil || crd.Kind != "CustomResourceDefinition" {
			continue
		}
		for _, v := range crd.Spec.Versions {
			set := map[string]bool{}
			walkSchema(v.Schema.OpenAPIV3Schema, "", set)
			for _, p := range sorted(set) {
				out = append(out, CRDField{CRD: crd.Metadata.Name, Version: v.Name, Path: p})
			}
		}
	}
	return out
}

func walkSchema(s map[string]any, prefix string, set map[string]bool) {
	if props, ok := s["properties"].(map[string]any); ok {
		for name, sub := range props {
			p := name
			if prefix != "" {
				p = prefix + "." + name
			}
			set[p] = true
			if m, ok := sub.(map[string]any); ok {
				walkSchema(m, p, set)
			}
		}
	}
	if items, ok := s["items"].(map[string]any); ok {
		walkSchema(items, prefix+"[]", set)
	}
	if extra, ok := s["additionalProperties"].(map[string]any); ok {
		walkSchema(extra, prefix+".*", set)
	}
	for _, key := range []string{"allOf", "anyOf", "oneOf"} {
		list, _ := s[key].([]any)
		for _, sub := range list {
			if m, ok := sub.(map[string]any); ok {
				walkSchema(m, prefix, set)
			}
		}
	}
}

func sorted(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, strings.TrimPrefix(k, "."))
	}
	sort.Strings(out)
	return out
}
