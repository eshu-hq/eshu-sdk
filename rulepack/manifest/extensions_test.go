// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package manifest_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack/manifest"
)

// codeMetadataManifestYAML mirrors the code-metadata entries of Eshu core's
// bundled manifest: composite edge endpoints, a foreign-owner target fence,
// legacy-owner adoption, required edge endpoints, and both delta_retraction
// modes.
const codeMetadataManifestYAML = `
api_version: rule-pack-manifest/v1
packs:
  - file: code/runtime_declaration_projection.yaml
    domain: runtime_declaration_projection
    worker_lane: reducer-correlation
    evidence_source: reducer/runtime_declaration
    adopt_legacy_owner: true
    require_edge_endpoints: true
    grants:
      node_labels: [RuntimeDeclaration]
      labels: [Repository]
      edge_types: [DECLARES_RUNTIME]
    edges:
      DECLARES_RUNTIME:
        source_label: Repository
        source_key: id
        target_label: RuntimeDeclaration
        target_keys: [repo_id, relative_path, line_number, runtime, order_index]
        preserve_foreign_target_owner: true
    property_types:
      line_number: int
      order_index: int
    delta_retraction:
      mode: repo_path_fenced
      repo_property: repo_id
      path_property: relative_path

  - file: code/codeowners_ownership.yaml
    domain: codeowners_ownership
    worker_lane: reducer-code-search
    evidence_source: reducer/codeowners
    adopt_legacy_owner: true
    adopt_unowned_stub_labels: [CodeownerTeam]
    require_edge_endpoints: true
    grants:
      node_labels: [CodeownerTeam]
      labels: [Repository]
      edge_types: [DECLARES_CODEOWNER]
    edges:
      DECLARES_CODEOWNER:
        source_label: Repository
        source_key: id
        target_label: CodeownerTeam
        target_key: ref
    property_types:
      order_index: int
    delta_retraction:
      mode: candidate_paths_whole_repo
      candidate_paths:
        - .github/CODEOWNERS
        - CODEOWNERS
        - docs/CODEOWNERS
`

func TestDecodeManifestCodeMetadataExtensions(t *testing.T) {
	t.Parallel()

	m, err := manifest.DecodeManifest([]byte(codeMetadataManifestYAML))
	if err != nil {
		t.Fatalf("DecodeManifest() error = %v", err)
	}
	if err := m.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	runtime, owners := m.Packs[0], m.Packs[1]

	if !runtime.AdoptLegacyOwner || !runtime.RequireEdgeEndpoints {
		t.Fatalf("runtime entry flags = %+v", runtime)
	}
	if dr := runtime.DeltaRetraction; dr == nil || dr.Mode != manifest.DeltaRetractionRepoPathFenced ||
		dr.RepoProperty != "repo_id" || dr.PathProperty != "relative_path" {
		t.Fatalf("runtime delta_retraction = %+v", runtime.DeltaRetraction)
	}
	b := runtime.Edges["DECLARES_RUNTIME"]
	if !b.PreserveForeignTargetOwner {
		t.Fatalf("DECLARES_RUNTIME preserve_foreign_target_owner = false")
	}
	if got := b.SourceIdentityKeys(); !slices.Equal(got, []string{"id"}) {
		t.Fatalf("SourceIdentityKeys() = %v, want [id]", got)
	}
	wantTarget := []string{"repo_id", "relative_path", "line_number", "runtime", "order_index"}
	if got := b.TargetIdentityKeys(); !slices.Equal(got, wantTarget) {
		t.Fatalf("TargetIdentityKeys() = %v, want %v", got, wantTarget)
	}

	if !slices.Equal(owners.AdoptUnownedStubLabels, []string{"CodeownerTeam"}) {
		t.Fatalf("adopt_unowned_stub_labels = %v", owners.AdoptUnownedStubLabels)
	}
	if dr := owners.DeltaRetraction; dr == nil || dr.Mode != manifest.DeltaRetractionCandidatePathsWholeRepo ||
		len(dr.CandidatePaths) != 3 {
		t.Fatalf("owners delta_retraction = %+v", owners.DeltaRetraction)
	}
	if got := owners.Edges["DECLARES_CODEOWNER"].TargetIdentityKeys(); !slices.Equal(got, []string{"ref"}) {
		t.Fatalf("TargetIdentityKeys() = %v, want [ref]", got)
	}
}

func TestEdgeBindingIdentityKeysEmpty(t *testing.T) {
	t.Parallel()

	var b manifest.EdgeBinding
	if got := b.SourceIdentityKeys(); got != nil {
		t.Fatalf("SourceIdentityKeys() = %v, want nil", got)
	}
	if got := b.TargetIdentityKeys(); got != nil {
		t.Fatalf("TargetIdentityKeys() = %v, want nil", got)
	}
}

func TestManifestValidateRejectsExtensionViolations(t *testing.T) {
	t.Parallel()

	clone := func(fn func(m *manifest.Manifest)) manifest.Manifest {
		m, err := manifest.DecodeManifest([]byte(codeMetadataManifestYAML))
		if err != nil {
			t.Fatal(err)
		}
		fn(&m)
		return m
	}
	runtimeEdge := func(m *manifest.Manifest, fn func(*manifest.EdgeBinding)) {
		b := m.Packs[0].Edges["DECLARES_RUNTIME"]
		fn(&b)
		m.Packs[0].Edges["DECLARES_RUNTIME"] = b
	}
	cases := map[string]manifest.Manifest{
		"both source_key and source_keys": clone(func(m *manifest.Manifest) {
			runtimeEdge(m, func(b *manifest.EdgeBinding) { b.SourceKeys = []string{"id"} })
		}),
		"neither source_key nor source_keys": clone(func(m *manifest.Manifest) {
			runtimeEdge(m, func(b *manifest.EdgeBinding) { b.SourceKey = "" })
		}),
		"both target_key and target_keys": clone(func(m *manifest.Manifest) {
			runtimeEdge(m, func(b *manifest.EdgeBinding) { b.TargetKey = "uid" })
		}),
		"neither target_key nor target_keys": clone(func(m *manifest.Manifest) {
			runtimeEdge(m, func(b *manifest.EdgeBinding) { b.TargetKeys = nil })
		}),
		"blank source_key": clone(func(m *manifest.Manifest) {
			runtimeEdge(m, func(b *manifest.EdgeBinding) { b.SourceKey = "  " })
		}),
		"blank target_label": clone(func(m *manifest.Manifest) {
			runtimeEdge(m, func(b *manifest.EdgeBinding) { b.TargetLabel = " " })
		}),
		"blank target_keys entry": clone(func(m *manifest.Manifest) {
			runtimeEdge(m, func(b *manifest.EdgeBinding) { b.TargetKeys = []string{"repo_id", " "} })
		}),
		"duplicate target_keys entry": clone(func(m *manifest.Manifest) {
			runtimeEdge(m, func(b *manifest.EdgeBinding) { b.TargetKeys = []string{"repo_id", "repo_id"} })
		}),
		"preserve_foreign_target_owner ungranted target": clone(func(m *manifest.Manifest) {
			m.Packs[0].Grants.NodeLabels = nil
		}),
		"stub labels without adopt_legacy_owner": clone(func(m *manifest.Manifest) {
			m.Packs[1].AdoptLegacyOwner = false
		}),
		"blank stub label": clone(func(m *manifest.Manifest) {
			m.Packs[1].AdoptUnownedStubLabels = []string{"  "}
		}),
		"unknown delta mode": clone(func(m *manifest.Manifest) {
			m.Packs[0].DeltaRetraction.Mode = "nope"
		}),
		"repo_path_fenced blank repo_property": clone(func(m *manifest.Manifest) {
			m.Packs[0].DeltaRetraction.RepoProperty = " "
		}),
		"repo_path_fenced blank path_property": clone(func(m *manifest.Manifest) {
			m.Packs[0].DeltaRetraction.PathProperty = ""
		}),
		"repo_path_fenced with candidate_paths": clone(func(m *manifest.Manifest) {
			m.Packs[0].DeltaRetraction.CandidatePaths = []string{"CODEOWNERS"}
		}),
		"candidate_paths mode with repo_property": clone(func(m *manifest.Manifest) {
			m.Packs[1].DeltaRetraction.RepoProperty = "repo_id"
		}),
		"candidate_paths mode with path_property": clone(func(m *manifest.Manifest) {
			m.Packs[1].DeltaRetraction.PathProperty = "relative_path"
		}),
		"candidate_paths mode without paths": clone(func(m *manifest.Manifest) {
			m.Packs[1].DeltaRetraction.CandidatePaths = nil
		}),
		"blank candidate path": clone(func(m *manifest.Manifest) {
			m.Packs[1].DeltaRetraction.CandidatePaths = []string{"CODEOWNERS", " "}
		}),
	}
	for name, m := range cases {
		if err := m.Validate(); !errors.Is(err, manifest.ErrManifest) {
			t.Errorf("%s: Validate() = %v, want ErrManifest", name, err)
		}
	}
}

func TestDecodeManifestRejectsUnknownExtensionField(t *testing.T) {
	t.Parallel()

	data := []byte(codeMetadataManifestYAML + "    orphan_only: true\n")
	if _, err := manifest.DecodeManifest(data); !errors.Is(err, manifest.ErrManifest) {
		t.Fatalf("DecodeManifest(orphan_only) = %v, want ErrManifest", err)
	}
}
