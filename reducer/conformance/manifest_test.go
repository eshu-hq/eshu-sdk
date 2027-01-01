// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

func TestManifestValidate(t *testing.T) {
	t.Parallel()
	if err := testManifest().Validate(); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
	tests := []struct {
		name   string
		mutate func(*Manifest)
		want   string
	}{
		{"api version", func(m *Manifest) { m.APIVersion = "v1" }, "apiVersion"},
		{"kind", func(m *Manifest) { m.Kind = "Other" }, "kind"},
		{"blank id", func(m *Manifest) { m.Metadata.ID = "" }, "metadata.id"},
		{"bad id", func(m *Manifest) { m.Metadata.ID = "Bad ID" }, "metadata.id"},
		{"blank name", func(m *Manifest) { m.Metadata.Name = " " }, "metadata.name"},
		{"bad publisher", func(m *Manifest) { m.Metadata.Publisher = "A B" }, "metadata.publisher"},
		{"version", func(m *Manifest) { m.Metadata.Version = "1.0" }, "metadata.version"},
		{"core range missing", func(m *Manifest) { m.Spec.CompatibleCore = "" }, "compatibleCore is required"},
		{"core range bad", func(m *Manifest) { m.Spec.CompatibleCore = ">=x" }, "comparator"},
		{"component type", func(m *Manifest) { m.Spec.ComponentType = "collector" }, "componentType"},
		{"protocol missing", func(m *Manifest) { m.Spec.Runtime.SDKProtocol = "" }, "sdkProtocol is required"},
		{"protocol", func(m *Manifest) { m.Spec.Runtime.SDKProtocol = "collector-sdk/v1alpha1" }, "unsupported"},
		{"adapter missing", func(m *Manifest) { m.Spec.Runtime.Adapter = "" }, "adapter is required"},
		{"adapter", func(m *Manifest) { m.Spec.Runtime.Adapter = "vm" }, "unsupported"},
		{"no artifacts", func(m *Manifest) { m.Spec.Artifacts = nil }, "artifacts"},
		{"artifact platform", func(m *Manifest) { m.Spec.Artifacts[0].Platform = "" }, "platform"},
		{"artifact image", func(m *Manifest) { m.Spec.Artifacts[0].Image = "" }, "image is required"},
		{"artifact tag", func(m *Manifest) { m.Spec.Artifacts[0].Image = "registry.example.com/acme/reducer:latest" }, "digest pinned"},
		{"artifact short digest", func(m *Manifest) { m.Spec.Artifacts[0].Image = "r/x@sha256:abc" }, "digest pinned"},
		{"no input facts", func(m *Manifest) { m.Spec.InputFacts = nil }, "inputFacts"},
		{"input fact version", func(m *Manifest) { m.Spec.InputFacts[0].SchemaVersions = []string{"v1"} }, "semantic"},
		{"no graph surface", func(m *Manifest) { m.Spec.Graph = GraphSurface{} }, "graph"},
		{"bad label", func(m *Manifest) { m.Spec.Graph.Labels = []string{"A) DETACH DELETE (b"} }, "labels"},
		{"zero quota", func(m *Manifest) { m.Spec.Quotas.MaxIntentsPerClaim = 0 }, "quotas"},
		{"quota ceiling", func(m *Manifest) { m.Spec.Quotas.MaxBytesPerIntent = reducer.MaxBytesPerIntentCeiling + 1 }, "quotas"},
	}
	for _, tt := range tests {
		m := testManifest()
		tt.mutate(&m)
		err := m.Validate()
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: err = %v, want text %q", tt.name, err, tt.want)
		}
	}
}

func TestManifestContractAndQuotas(t *testing.T) {
	t.Parallel()
	m := testManifest()
	contract := m.Contract()
	if err := contract.Validate(); err != nil {
		t.Fatalf("derived contract invalid: %v", err)
	}
	contract.Labels[0] = "Mutated"
	contract.Facts[0].SchemaVersions[0] = "9.9.9"
	if m.Spec.Graph.Labels[0] != "Service" || m.Spec.InputFacts[0].SchemaVersions[0] != "1.0.0" {
		t.Fatal("Contract() must copy, not alias, the manifest slices")
	}
	q := m.Quotas()
	if q.MaxFactsPerGeneration != 1000 || q.MaxIntentsPerClaim != 1000 || q.MaxBytesPerIntent != 8192 {
		t.Fatalf("quotas = %+v", q)
	}
}

func TestManifestDecodesFromJSON(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(testManifest())
	if err != nil {
		t.Fatal(err)
	}
	var back Manifest
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if err := back.Validate(); err != nil {
		t.Fatalf("round-tripped manifest invalid: %v", err)
	}
	for _, field := range []string{`"apiVersion"`, `"componentType"`, `"inputFacts"`, `"edgeTypes"`, `"findingKinds"`, `"maxBytesPerIntent"`, `"sdkProtocol"`} {
		if !strings.Contains(string(raw), field) {
			t.Errorf("manifest JSON lacks %s", field)
		}
	}
}
