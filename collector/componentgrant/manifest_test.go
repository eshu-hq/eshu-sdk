// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package componentgrant

import (
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"
)

const testImage = "ghcr.io/eshu-hq/eshu-collector-document-import@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func validManifest() Manifest {
	return Manifest{
		APIVersion: "eshu.dev/v1alpha1",
		Kind:       "ComponentPackage",
		Metadata: Metadata{
			ID:        testProducerID,
			Name:      "Document import collector",
			Publisher: "eshu-hq",
			Version:   testVersion,
		},
		Spec: Spec{
			CompatibleCore: ">=0.0.5 <0.2.0",
			ComponentType:  ComponentTypeCollector,
			CollectorKinds: []string{testScope},
			Runtime: RuntimeContract{
				SDKProtocol: CollectorSDKProtocolV1Alpha1,
				Adapter:     RuntimeAdapterProcess,
			},
			Artifacts: []Artifact{{Platform: "linux/amd64", Image: testImage}},
			EmittedFacts: []FactFamily{
				{
					Kind:             "documentation_document",
					PayloadSchemaRef: "documentation_document",
					SchemaVersions:   []string{"1.0.0"},
					SourceConfidence: []string{"observed"},
				},
				{
					Kind:             "documentation_section",
					PayloadSchemaRef: "documentation_section",
					SchemaVersions:   []string{"1.1.0"},
					SourceConfidence: []string{"observed"},
				},
			},
			ConsumerContracts: ConsumerContracts{
				Reducer: ReducerContract{Phases: []string{"documentation_materialization"}},
			},
			Telemetry: Telemetry{MetricsPrefix: "eshu_dp_ocr_"},
		},
	}
}

func liveGrants(now time.Time) []ProducerGrant {
	return []ProducerGrant{baseGrant(now), sectionGrant(now)}
}

func TestManifestValidationClosedKindsAndArtifacts(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	governed := DocumentationGovernedKinds()
	grants := liveGrants(now)

	if err := validManifest().ValidateWithGrantsAt(grants, governed, now); err != nil {
		t.Fatalf("valid manifest with grants failed: %v", err)
	}
	if err := validManifest().ValidateWithGrantsAt(nil, governed, now); err == nil {
		t.Fatal("valid manifest without grants succeeded, want error")
	}
	if err := validManifest().ValidateWithGrantsAt(grants, nil, now); err == nil {
		t.Fatal("valid manifest with an empty governed set succeeded, want error")
	}

	deny := []struct {
		name   string
		mutate func(*Manifest)
		grants []ProducerGrant
	}{
		{name: "non-governed custom kind", mutate: func(m *Manifest) {
			m.Spec.EmittedFacts = append(m.Spec.EmittedFacts, FactFamily{
				Kind: "dev.example.custom", SchemaVersions: []string{"1.0.0"},
				SourceConfidence: []string{"observed"},
			})
		}},
		{name: "ungoverned schema version even with covering grant", mutate: func(m *Manifest) {
			m.Spec.EmittedFacts[0].SchemaVersions = []string{"2.0.0"}
		}, grants: append(liveGrants(now), ProducerGrant{
			ProducerID: testProducerID, Version: testVersion, Kind: "documentation_document",
			SchemaVersions: []string{"2.0.0"}, Scope: testScope, ExpiresAt: now.Add(time.Hour),
		})},
		{name: "v-prefixed schema version", mutate: func(m *Manifest) {
			m.Spec.EmittedFacts[0].SchemaVersions = []string{"v1.0.0"}
		}},
		{name: "disallowed payloadSchemaRef", mutate: func(m *Manifest) {
			m.Spec.EmittedFacts[0].PayloadSchemaRef = "repository"
		}},
		{name: "empty payloadSchemaRef family without versions", mutate: func(m *Manifest) {
			m.Spec.EmittedFacts[0].SchemaVersions = nil
		}},
		{name: "unknown source confidence", mutate: func(m *Manifest) {
			m.Spec.EmittedFacts[0].SourceConfidence = []string{"unknown"}
		}},
		{name: "invalid source confidence", mutate: func(m *Manifest) {
			m.Spec.EmittedFacts[0].SourceConfidence = []string{"guessed"}
		}},
		{name: "missing source confidence", mutate: func(m *Manifest) {
			m.Spec.EmittedFacts[0].SourceConfidence = nil
		}},
		{name: "non-canonical source confidence", mutate: func(m *Manifest) {
			m.Spec.EmittedFacts[0].SourceConfidence = []string{" observed"}
		}},
		{name: "no emitted facts", mutate: func(m *Manifest) {
			m.Spec.EmittedFacts = nil
		}},
		{name: "no artifacts", mutate: func(m *Manifest) {
			m.Spec.Artifacts = nil
		}},
		{name: "bad apiVersion", mutate: func(m *Manifest) { m.APIVersion = "v2" }},
		{name: "bad kind", mutate: func(m *Manifest) { m.Kind = "Widget" }},
		{name: "bad metadata id", mutate: func(m *Manifest) { m.Metadata.ID = "Dev.Bad_ID" }},
		{name: "missing name", mutate: func(m *Manifest) { m.Metadata.Name = " " }},
		{name: "non-semver metadata version", mutate: func(m *Manifest) { m.Metadata.Version = "0.1" }},
		{name: "missing compatibleCore", mutate: func(m *Manifest) { m.Spec.CompatibleCore = "" }},
		{name: "wrong component type", mutate: func(m *Manifest) { m.Spec.ComponentType = "parser" }},
		{name: "no collector kinds", mutate: func(m *Manifest) { m.Spec.CollectorKinds = nil }},
		{name: "unsupported protocol", mutate: func(m *Manifest) {
			m.Spec.Runtime.SDKProtocol = "collector-sdk/v9"
		}},
		{name: "missing protocol", mutate: func(m *Manifest) { m.Spec.Runtime.SDKProtocol = "" }},
		{name: "unsupported adapter", mutate: func(m *Manifest) { m.Spec.Runtime.Adapter = "wasm" }},
		{name: "revoked grants only", grants: mutateGrant(now, func(g *ProducerGrant) { g.Revoked = true })},
		{name: "expired grants only", grants: []ProducerGrant{
			mutateGrant(now, func(g *ProducerGrant) { g.ExpiresAt = now })[0],
			sectionGrant(now),
		}},
	}
	for _, tc := range deny {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			manifest := validManifest()
			if tc.mutate != nil {
				tc.mutate(&manifest)
			}
			effective := grants
			if tc.grants != nil {
				effective = tc.grants
			}
			if err := manifest.ValidateWithGrantsAt(effective, governed, now); err == nil {
				t.Fatalf("manifest %q validated, want denial", tc.name)
			}
		})
	}
}

func TestManifestValidateWithGrantsUsesCurrentTime(t *testing.T) {
	t.Parallel()

	grants := []ProducerGrant{
		{
			ProducerID: testProducerID, Version: testVersion, Kind: "documentation_document",
			SchemaVersions: []string{"1.0.0"}, Scope: testScope, ExpiresAt: time.Now().Add(time.Hour),
		},
		{
			ProducerID: testProducerID, Version: testVersion, Kind: "documentation_section",
			SchemaVersions: []string{"1.1.0"}, Scope: testScope, ExpiresAt: time.Now().Add(time.Hour),
		},
	}
	if err := validManifest().ValidateWithGrants(grants, DocumentationGovernedKinds()); err != nil {
		t.Fatalf("ValidateWithGrants with live grants: %v", err)
	}
}

func TestManifestSemverShapes(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	for version, wantErr := range map[string]bool{
		"0.1.0":            false,
		"v0.1.0":           false,
		"0.1.0-alpha.1":    false,
		"0.1.0+build.5":    false,
		"0.1.0-rc.1+build": false,
		"0.1":              true,
		"1":                true,
		"latest":           true,
		"0.1.0 ":           true,
		"0.1.0.1":          true,
	} {
		manifest := validManifest()
		manifest.Metadata.Version = version
		grants := liveGrants(now)
		for i := range grants {
			grants[i].Version = version
		}
		err := manifest.ValidateWithGrantsAt(grants, DocumentationGovernedKinds(), now)
		if wantErr && err == nil {
			t.Errorf("version %q validated, want semver denial", version)
		}
		if !wantErr && err != nil {
			t.Errorf("version %q denied: %v", version, err)
		}
	}
}

func TestArtifactValidateDigestGate(t *testing.T) {
	t.Parallel()

	const hex64 = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	bad := []Artifact{
		{Platform: "", Image: "ghcr.io/eshu-hq/x@sha256:" + hex64},
		{Platform: "linux/amd64", Image: ""},
		{Platform: "linux/amd64", Image: "ghcr.io/eshu-hq/x:latest"},
		{Platform: "linux/amd64", Image: "ghcr.io/eshu-hq/x@sha256:1234"},
		{Platform: "linux/amd64", Image: "ghcr.io/eshu-hq/x@evil.registry/attacker/img@sha256:" + hex64},
		{Platform: "linux/amd64", Image: "@sha256:" + hex64},
		{Platform: "linux/amd64", Image: "ghcr.io/eshu-hq/x @sha256:" + hex64},
	}
	for _, artifact := range bad {
		if err := artifact.Validate(); err == nil {
			t.Errorf("Artifact(%+v).Validate() = nil, want error", artifact)
		}
	}
	if err := (Artifact{Platform: "linux/arm64", Image: testImage}).Validate(); err != nil {
		t.Fatalf("valid artifact denied: %v", err)
	}
}

// Both import collectors' checked-in manifest.yaml files must decode into
// Manifest and validate against live grants with the documentation
// governed set, so either collector can adopt this package verbatim.
func TestManifestYAMLParityBothCollectors(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	governed := DocumentationGovernedKinds()

	cases := []struct {
		name       string
		manifest   string
		producerID string
	}{
		{name: "document-import manifest.yaml", producerID: "dev.eshu.collector.document_import", manifest: `
apiVersion: eshu.dev/v1alpha1
kind: ComponentPackage
metadata:
  id: dev.eshu.collector.document_import
  name: Document import collector (OCR satellite caller)
  publisher: eshu-hq
  version: 0.1.0
spec:
  compatibleCore: ">=0.0.5 <0.2.0"
  componentType: collector
  collectorKinds:
    - documentation
  runtime:
    sdkProtocol: collector-sdk/v1alpha1
    adapter: process
  artifacts:
    - platform: linux/amd64
      image: ghcr.io/eshu-hq/eshu-collector-document-import@sha256:1f5c4b85319aad295045b5fefe7a22f996716a07bbf387d1160b22d24e00e1d6
    - platform: linux/arm64
      image: ghcr.io/eshu-hq/eshu-collector-document-import@sha256:027266a23356c9d446ec54a304660326062ee240034e4725113af18a44e21617
  emittedFacts:
    - kind: documentation_document
      payloadSchemaRef: documentation_document
      schemaVersions:
        - 1.0.0
      sourceConfidence:
        - observed
    - kind: documentation_section
      payloadSchemaRef: documentation_section
      schemaVersions:
        - 1.1.0
      sourceConfidence:
        - observed
  consumerContracts:
    reducer:
      phases:
        - documentation_materialization
  telemetry:
    metricsPrefix: eshu_dp_ocr_
`},
		{name: "media-import manifest.yaml", producerID: "dev.eshu.collector.media_import", manifest: `
apiVersion: eshu.dev/v1alpha1
kind: ComponentPackage
metadata:
  id: dev.eshu.collector.media_import
  name: Media-import transcription collector
  publisher: eshu-hq
  version: 0.1.0
spec:
  compatibleCore: ">=0.0.5 <0.2.0"
  componentType: collector
  collectorKinds:
    - documentation
  runtime:
    sdkProtocol: collector-sdk/v1alpha1
    adapter: process
  artifacts:
    - platform: linux/amd64
      image: ghcr.io/eshu-hq/eshu-collector-media-import@sha256:bae515ec1b7543696a1641eccbfa7c5e6c73220702573c54690f771eee455ce4
    - platform: linux/arm64
      image: ghcr.io/eshu-hq/eshu-collector-media-import@sha256:348d7ae76d875e52eb95ebfc25ede0599dc959e7d4fd74a0a2c3efdba98bfb22
  emittedFacts:
    - kind: documentation_document
      schemaVersions:
        - 1.0.0
      sourceConfidence:
        - observed
    - kind: documentation_section
      schemaVersions:
        - 1.1.0
      sourceConfidence:
        - observed
  consumerContracts:
    reducer:
      phases:
        - documentation_materialization
  telemetry:
    metricsPrefix: eshu_dp_media_transcript_
`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var manifest Manifest
			if err := yaml.Unmarshal([]byte(tc.manifest), &manifest); err != nil {
				t.Fatalf("yaml.Unmarshal: %v", err)
			}
			if manifest.Metadata.ID != tc.producerID {
				t.Fatalf("metadata.id = %q, want %q", manifest.Metadata.ID, tc.producerID)
			}
			if len(manifest.Spec.EmittedFacts) != 2 || len(manifest.Spec.Artifacts) != 2 {
				t.Fatalf("manifest decoded incompletely: %+v", manifest.Spec)
			}
			grants := []ProducerGrant{
				{
					ProducerID: tc.producerID, Version: "0.1.0", Kind: "documentation_document",
					SchemaVersions: []string{"1.0.0"}, Scope: "documentation", ExpiresAt: now.Add(time.Hour),
				},
				{
					ProducerID: tc.producerID, Version: "0.1.0", Kind: "documentation_section",
					SchemaVersions: []string{"1.1.0"}, Scope: "documentation", ExpiresAt: now.Add(time.Hour),
				},
			}
			if err := manifest.ValidateWithGrantsAt(grants, governed, now); err != nil {
				t.Fatalf("%s did not validate against live grants: %v", tc.name, err)
			}
			if err := manifest.ValidateWithGrantsAt(nil, governed, now); err == nil {
				t.Fatalf("%s validated without grants, want denial", tc.name)
			}
		})
	}
}

func TestManifestErrorsDoNotEchoGrantContents(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	grants := []ProducerGrant{{
		ProducerID: testProducerID, Version: testVersion, Kind: "documentation_document",
		SchemaVersions: []string{"SECRET-GRANT-VERSION"}, Scope: "SECRET-GRANT-SCOPE",
		ExpiresAt: now.Add(time.Hour),
	}}
	err := validManifest().ValidateWithGrantsAt(grants, DocumentationGovernedKinds(), now)
	if err == nil {
		t.Fatal("manifest validated against an unrelated secret-bearing grant")
	}
	if strings.Contains(err.Error(), "SECRET-GRANT") {
		t.Fatalf("validation error echoes grant contents: %v", err)
	}
}
