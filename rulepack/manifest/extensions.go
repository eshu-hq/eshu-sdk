// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package manifest

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Supported delta_retraction modes.
const (
	// DeltaRetractionRepoPathFenced fences delta-generation retraction to the
	// changed files of each repository, keyed by RepoProperty and
	// PathProperty on the written graph elements.
	DeltaRetractionRepoPathFenced = "repo_path_fenced"
	// DeltaRetractionCandidatePathsWholeRepo retracts a repository's writes
	// whole, but only when a delta generation touches one of CandidatePaths.
	DeltaRetractionCandidatePathsWholeRepo = "candidate_paths_whole_repo"
)

// DeltaRetraction configures repository-scoped delta-aware retraction for a
// git-backed rule pack so incremental delta generations never wipe unchanged
// files while full generations still sweep the whole repository.
//
// In repo_path_fenced mode RepoProperty and PathProperty are required and
// CandidatePaths is forbidden. In candidate_paths_whole_repo mode
// CandidatePaths is required and RepoProperty and PathProperty are forbidden.
// Hosts additionally check RepoProperty and PathProperty against their graph
// property-name rules.
type DeltaRetraction struct {
	Mode           string   `yaml:"mode" json:"mode"`
	RepoProperty   string   `yaml:"repo_property,omitempty" json:"repo_property,omitempty"`
	PathProperty   string   `yaml:"path_property,omitempty" json:"path_property,omitempty"`
	CandidatePaths []string `yaml:"candidate_paths,omitempty" json:"candidate_paths,omitempty"`
}

// validateEdges checks every edge binding of entry i in sorted edge-type
// order, so the first reported violation is deterministic.
func validateEdges(i int, e Entry) error {
	for _, edgeType := range slices.Sorted(maps.Keys(e.Edges)) {
		b := e.Edges[edgeType]
		if strings.TrimSpace(b.SourceLabel) == "" || strings.TrimSpace(b.TargetLabel) == "" {
			return fmt.Errorf("%w: packs[%d].edges[%q] requires source_label and target_label", ErrManifest, i, edgeType)
		}
		if err := validateEndpointKeys(i, edgeType, "source", b.SourceKey, b.SourceKeys); err != nil {
			return err
		}
		if err := validateEndpointKeys(i, edgeType, "target", b.TargetKey, b.TargetKeys); err != nil {
			return err
		}
		if b.PreserveForeignTargetOwner && !slices.Contains(e.Grants.NodeLabels, b.TargetLabel) {
			return fmt.Errorf("%w: packs[%d].edges[%q] preserve_foreign_target_owner requires target label %q in grants.node_labels", ErrManifest, i, edgeType, b.TargetLabel)
		}
	}
	return nil
}

// validateEndpointKeys requires exactly one of the single key or the composite
// key list, with no blank or duplicate composite entries.
func validateEndpointKeys(i int, edgeType, end, single string, composite []string) error {
	if (single != "") == (len(composite) > 0) {
		return fmt.Errorf("%w: packs[%d].edges[%q] must set exactly one of %s_key or %s_keys", ErrManifest, i, edgeType, end, end)
	}
	if single != "" {
		if strings.TrimSpace(single) == "" {
			return fmt.Errorf("%w: packs[%d].edges[%q].%s_key must not be blank", ErrManifest, i, edgeType, end)
		}
		return nil
	}
	seen := make(map[string]struct{}, len(composite))
	for j, k := range composite {
		if strings.TrimSpace(k) == "" {
			return fmt.Errorf("%w: packs[%d].edges[%q].%s_keys[%d] must not be blank", ErrManifest, i, edgeType, end, j)
		}
		if _, dup := seen[k]; dup {
			return fmt.Errorf("%w: packs[%d].edges[%q].%s_keys has duplicate key %q", ErrManifest, i, edgeType, end, k)
		}
		seen[k] = struct{}{}
	}
	return nil
}

// validateAdoption checks the host-independent adoption prerequisites:
// adopt_unowned_stub_labels requires adopt_legacy_owner and no blank entries.
// Whether a pack may adopt at all (embedded only) and which labels are
// eligible stay host policy.
func validateAdoption(i int, e Entry) error {
	if len(e.AdoptUnownedStubLabels) == 0 {
		return nil
	}
	if !e.AdoptLegacyOwner {
		return fmt.Errorf("%w: packs[%d].adopt_unowned_stub_labels requires adopt_legacy_owner: true", ErrManifest, i)
	}
	for j, label := range e.AdoptUnownedStubLabels {
		if strings.TrimSpace(label) == "" {
			return fmt.Errorf("%w: packs[%d].adopt_unowned_stub_labels[%d] must not be blank", ErrManifest, i, j)
		}
	}
	return nil
}

// validateDeltaRetraction checks the mode and the fields each mode requires or
// forbids, matching the host's compile-time checks apart from graph
// property-name grammar.
func validateDeltaRetraction(i int, dr DeltaRetraction) error {
	mode := strings.TrimSpace(dr.Mode)
	repo, path := strings.TrimSpace(dr.RepoProperty), strings.TrimSpace(dr.PathProperty)
	switch mode {
	case DeltaRetractionRepoPathFenced:
		if repo == "" {
			return fmt.Errorf("%w: packs[%d].delta_retraction.repo_property is required in %s mode", ErrManifest, i, mode)
		}
		if path == "" {
			return fmt.Errorf("%w: packs[%d].delta_retraction.path_property is required in %s mode", ErrManifest, i, mode)
		}
		if len(dr.CandidatePaths) > 0 {
			return fmt.Errorf("%w: packs[%d].delta_retraction.candidate_paths is forbidden in %s mode", ErrManifest, i, mode)
		}
	case DeltaRetractionCandidatePathsWholeRepo:
		if repo != "" || path != "" {
			return fmt.Errorf("%w: packs[%d].delta_retraction repo_property/path_property are forbidden in %s mode", ErrManifest, i, mode)
		}
		if len(dr.CandidatePaths) == 0 {
			return fmt.Errorf("%w: packs[%d].delta_retraction.candidate_paths requires at least one path", ErrManifest, i)
		}
		for j, p := range dr.CandidatePaths {
			if strings.TrimSpace(p) == "" {
				return fmt.Errorf("%w: packs[%d].delta_retraction.candidate_paths[%d] must not be blank", ErrManifest, i, j)
			}
		}
	default:
		return fmt.Errorf("%w: packs[%d].delta_retraction has unsupported mode %q", ErrManifest, i, dr.Mode)
	}
	return nil
}
