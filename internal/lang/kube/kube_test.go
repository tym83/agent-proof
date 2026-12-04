package kube_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/tym83/agent-proof/internal/lang/kube"
)

func TestValuesPaths(t *testing.T) {
	t.Parallel()
	paths, err := kube.ValuesPaths([]byte(`{"type":"object","properties":{
		"replicas":{"type":"integer"},
		"image":{"type":"object","properties":{"tag":{"type":"string"}}},
		"hosts":{"type":"array","items":{"type":"object","properties":{"name":{"type":"string"}}}},
		"labels":{"type":"object","additionalProperties":{"type":"object","properties":{"v":{"type":"string"}}}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"hosts", "hosts[].name", "image", "image.tag", "labels", "labels.*.v", "replicas"}
	if d := cmp.Diff(want, sorted(paths)); d != "" {
		t.Errorf("paths (-want +got):\n%s", d)
	}
}

func TestCRDFields(t *testing.T) {
	t.Parallel()
	crd := []byte(`apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
metadata:
  name: packages.kubepkg.dev
spec:
  versions:
    - name: v1
      schema:
        openAPIV3Schema:
          type: object
          properties:
            spec:
              type: object
              properties:
                version: {type: string}
---
apiVersion: v1
kind: ConfigMap
metadata: {name: x}
`)
	var got []string
	for _, f := range kube.CRDFields(crd) {
		got = append(got, f.String())
	}
	want := []string{"packages.kubepkg.dev/v1:spec", "packages.kubepkg.dev/v1:spec.version"}
	if d := cmp.Diff(want, sorted(got)); d != "" {
		t.Errorf("fields (-want +got):\n%s", d)
	}
}

func sorted(s []string) []string {
	for i := range s {
		for j := i + 1; j < len(s); j++ {
			if s[j] < s[i] {
				s[i], s[j] = s[j], s[i]
			}
		}
	}
	return s
}
