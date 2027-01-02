// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/eshu-hq/eshu-sdk/factschema/docfacts"
	"golang.org/x/mod/semver"
)

var (
	sha256DigestPattern   = regexp.MustCompile(`^sha256:[A-Fa-f0-9]{64}$`)
	artifactDigestPattern = regexp.MustCompile(`@sha256:[A-Fa-f0-9]{64}$`)
	identifierPattern     = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*[a-z0-9]$|^[a-z0-9]$`)
)

// Validate checks a static community extension index without network or
// registry access. To reject core-owned fact kinds, call ValidateWithOptions
// with Options.ReservedFactKinds.
func Validate(index Index) Report {
	return ValidateWithOptions(index, Options{})
}

// ValidateWithOptions checks a static community extension index with caller
// options (such as core-owned fact-kind reservation).
func ValidateWithOptions(index Index, opts Options) Report {
	verifier := indexVerifier{
		opts:         opts,
		componentIDs: make(map[string]struct{}),
		factKinds:    make(map[string]factClaimOwner),
	}
	verifier.validate(index)
	return Report{
		Valid:  len(verifier.issues) == 0,
		Issues: verifier.issues,
	}
}

type factClaimOwner struct {
	componentID string
	firstParty  bool
}

type indexVerifier struct {
	opts         Options
	issues       []Issue
	componentIDs map[string]struct{}
	factKinds    map[string]factClaimOwner
}

func isFirstParty(entry Entry) bool {
	return strings.TrimSpace(entry.Publisher) == "eshu-hq" &&
		strings.TrimSpace(entry.LifecycleChannel) == ChannelFirstParty
}

func (v *indexVerifier) validate(index Index) {
	if strings.TrimSpace(index.APIVersion) != IndexAPIVersion {
		v.add(IssueMissingMetadata, "apiVersion", "", fmt.Sprintf("apiVersion must be %q", IndexAPIVersion))
	}
	if strings.TrimSpace(index.Kind) != IndexKind {
		v.add(IssueMissingMetadata, "kind", "", fmt.Sprintf("kind must be %q", IndexKind))
	}
	if len(index.Entries) == 0 {
		v.add(IssueMissingMetadata, "entries", "", "entries must include at least one extension")
		return
	}
	for i, entry := range index.Entries {
		v.validateEntry(i, entry)
	}
}

func (v *indexVerifier) validateEntry(index int, entry Entry) {
	prefix := fmt.Sprintf("entries[%d]", index)
	componentID := strings.TrimSpace(entry.ComponentID)
	if componentID == "" {
		v.add(IssueMissingMetadata, prefix+".componentId", "", "componentId is required")
	} else if _, exists := v.componentIDs[componentID]; exists {
		v.add(IssueDuplicateComponentID, prefix+".componentId", componentID, "componentId is already present in the index")
	} else {
		v.componentIDs[componentID] = struct{}{}
	}
	if strings.TrimSpace(entry.Publisher) == "" {
		v.add(IssueMissingMetadata, prefix+".publisher", componentID, "publisher is required")
	}
	if strings.TrimSpace(entry.Version) == "" {
		v.add(IssueMissingMetadata, prefix+".version", componentID, "version is required")
	}
	v.validateRequiredEntryShape(prefix, componentID, entry)
	v.validateComponentType(prefix, componentID, entry)
	v.validateChannel(prefix, componentID, entry)
	v.validateDigest(prefix+".manifestDigest", componentID, entry.ManifestDigest)
	v.validateArtifacts(prefix, componentID, entry.Artifacts)
	if strings.TrimSpace(entry.ComponentType) == ComponentTypeRulePack {
		v.validateRulePack(prefix, componentID, entry)
	} else if strings.TrimSpace(entry.ComponentType) == ComponentTypeCollector || strings.TrimSpace(entry.ComponentType) == "" {
		v.validateFacts(prefix, componentID, entry)
		v.validateConsumerContracts(prefix, componentID, entry.ConsumerContracts)
	}
	v.validateConformance(prefix, componentID, entry.Conformance)
	v.validatePublication(prefix, componentID, entry)
	if strings.TrimSpace(entry.Review.PR) == "" {
		v.add(IssueMissingReviewLink, prefix+".review.pr", componentID, "review PR link is required")
	}
	if entry.Revocation.Revoked && entry.Installable {
		v.add(IssueRevokedInstallable, prefix+".installable", componentID, "revoked entries must not be installable")
	}
}

func (v *indexVerifier) validateRequiredEntryShape(prefix, componentID string, entry Entry) {
	if strings.TrimSpace(entry.CompatibleCore) == "" {
		v.add(IssueMissingMetadata, prefix+".compatibleCore", componentID, "compatibleCore is required")
	}
	if strings.TrimSpace(entry.ComponentType) == "" {
		v.add(IssueMissingMetadata, prefix+".componentType", componentID, "componentType is required")
	}
	if strings.TrimSpace(entry.ComponentType) != ComponentTypeRulePack && len(entry.CollectorKinds) == 0 {
		v.add(IssueMissingMetadata, prefix+".collectorKinds", componentID, "at least one collector kind is required")
	}
	if strings.TrimSpace(entry.Telemetry.MetricsPrefix) == "" {
		v.add(IssueMissingMetadata, prefix+".telemetry.metricsPrefix", componentID, "telemetry metrics prefix is required")
	}
	if strings.TrimSpace(entry.Source.Repository) == "" {
		v.add(IssueMissingMetadata, prefix+".source.repository", componentID, "source repository is required")
	}
	if entry.Provenance.Required && strings.TrimSpace(entry.Provenance.Mode) == "" {
		v.add(IssueMissingMetadata, prefix+".provenance.mode", componentID, "provenance mode is required when provenance is required")
	}
	if entry.Provenance.Required && strings.TrimSpace(entry.Provenance.Signature) == "" {
		v.add(IssueMissingProvenanceSignature, prefix+".provenance.signature", componentID, "signature evidence is required when provenance is required")
	}
}

func (v *indexVerifier) validateChannel(prefix, componentID string, entry Entry) {
	switch strings.TrimSpace(entry.LifecycleChannel) {
	case ChannelExperimental, ChannelCommunityMaintained, ChannelVerified:
		return
	case ChannelFirstParty:
		if strings.TrimSpace(entry.Publisher) != "eshu-hq" {
			v.add(IssueUnsupportedChannel, prefix+".lifecycleChannel", componentID, "lifecycleChannel \"first-party\" is reserved for publisher \"eshu-hq\"")
		}
		return
	default:
		v.add(IssueUnsupportedChannel, prefix+".lifecycleChannel", componentID, fmt.Sprintf("unsupported lifecycle channel %q", entry.LifecycleChannel))
	}
}

func (v *indexVerifier) validateDigest(field, componentID, digest string) {
	trimmed := strings.TrimSpace(digest)
	if trimmed == "" {
		v.add(IssueMissingMetadata, field, componentID, "digest is required")
		return
	}
	if !sha256DigestPattern.MatchString(trimmed) {
		v.add(IssueMalformedDigest, field, componentID, "digest must use sha256 with 64 hex characters")
	}
}

func (v *indexVerifier) validateArtifacts(prefix, componentID string, artifacts []ArtifactRef) {
	if len(artifacts) == 0 {
		v.add(IssueMissingMetadata, prefix+".artifacts", componentID, "at least one artifact is required")
		return
	}
	for i, artifact := range artifacts {
		field := fmt.Sprintf("%s.artifacts[%d].image", prefix, i)
		image := strings.TrimSpace(artifact.Image)
		if image == "" {
			v.add(IssueMissingMetadata, field, componentID, "artifact image is required")
			continue
		}
		if !strings.Contains(image, "@sha256:") {
			v.add(IssueMutableArtifactTag, field, componentID, "artifact image must be digest pinned")
			continue
		}
		if !artifactDigestPattern.MatchString(image) {
			v.add(IssueMalformedDigest, field, componentID, "artifact digest must use sha256 with 64 hex characters")
		}
	}
}

func (v *indexVerifier) validateFacts(prefix, componentID string, entry Entry) {
	factClaims := entry.EmittedFacts
	if len(factClaims) == 0 {
		v.add(IssueMissingMetadata, prefix+".emittedFacts", componentID, "at least one emitted fact kind is required")
		return
	}
	firstParty := isFirstParty(entry)
	seenInEntry := make(map[string]struct{}, len(factClaims))
	for i, fact := range factClaims {
		field := fmt.Sprintf("%s.emittedFacts[%d].kind", prefix, i)
		kind := strings.TrimSpace(fact.Kind)
		if kind == "" {
			v.add(IssueMissingMetadata, field, componentID, "fact kind is required")
			continue
		}
		if kind != fact.Kind {
			v.add(IssueUnsupportedFactKind, field, componentID, "fact kind must be canonical without surrounding whitespace")
			continue
		}
		if !identifierPattern.MatchString(kind) {
			v.add(IssueUnsupportedFactKind, field, componentID, "fact kind must use lowercase letters, numbers, dots, underscores, or hyphens")
			continue
		}
		if !firstParty {
			if v.opts.ReservedFactKinds != nil && v.opts.ReservedFactKinds(kind) {
				v.add(IssueUnsupportedFactKind, field, componentID, "core-owned fact kinds cannot be claimed by community extensions")
				continue
			}
			if !strings.Contains(kind, ".") {
				v.add(IssueUnsupportedFactKind, field, componentID, "fact kind must be namespaced with a collision-resistant prefix")
				continue
			}
		}
		if len(fact.SchemaVersions) == 0 {
			v.add(IssueMissingMetadata, fmt.Sprintf("%s.emittedFacts[%d].schemaVersions", prefix, i), componentID, "at least one schema version is required")
		}
		v.validateSchemaVersions(prefix, componentID, i, fact.SchemaVersions)
		if len(fact.SourceConfidence) == 0 {
			v.add(IssueMissingMetadata, fmt.Sprintf("%s.emittedFacts[%d].sourceConfidence", prefix, i), componentID, "at least one source confidence value is required")
		}
		v.validateSourceConfidence(prefix, componentID, i, fact.SourceConfidence)
		if _, dup := seenInEntry[kind]; dup {
			v.add(IssueDuplicateFactKind, field, componentID, fmt.Sprintf("fact kind is already claimed by %q", componentID))
			continue
		}
		seenInEntry[kind] = struct{}{}
		if owner, exists := v.factKinds[kind]; exists {
			if !owner.firstParty || !firstParty {
				v.add(IssueDuplicateFactKind, field, componentID, fmt.Sprintf("fact kind is already claimed by %q", owner.componentID))
				continue
			}
		} else {
			v.factKinds[kind] = factClaimOwner{componentID: componentID, firstParty: firstParty}
		}
	}
}

func (v *indexVerifier) validateSchemaVersions(prefix, componentID string, factIndex int, versions []string) {
	for i, version := range versions {
		field := fmt.Sprintf("%s.emittedFacts[%d].schemaVersions[%d]", prefix, factIndex, i)
		normalized := normalizeSchemaVersion(version)
		if version != strings.TrimSpace(version) || !semver.IsValid(normalized) {
			v.add(IssueUnsupportedSchemaVersion, field, componentID, "schema version must be semantic versioning")
		}
	}
}

func (v *indexVerifier) validateSourceConfidence(prefix, componentID string, factIndex int, values []string) {
	for i, value := range values {
		field := fmt.Sprintf("%s.emittedFacts[%d].sourceConfidence[%d]", prefix, factIndex, i)
		if value != strings.TrimSpace(value) {
			v.add(IssueUnsupportedSourceConfidence, field, componentID, "source confidence must be canonical without surrounding whitespace")
			continue
		}
		if !docfacts.ValidSourceConfidence(docfacts.SourceConfidence(value)) {
			v.add(IssueUnsupportedSourceConfidence, field, componentID, "source confidence must be one of observed, reported, inferred, or derived")
		}
	}
}

func (v *indexVerifier) validateConsumerContracts(prefix, componentID string, contracts ConsumerContracts) {
	if len(contracts.Reducer.Phases) == 0 {
		v.add(IssueMissingConsumerContract, prefix+".consumerContracts.reducer.phases", componentID, "at least one reducer consumer phase is required")
		return
	}
	for i, phase := range contracts.Reducer.Phases {
		if strings.TrimSpace(phase) == "" {
			v.add(IssueMissingConsumerContract, fmt.Sprintf("%s.consumerContracts.reducer.phases[%d]", prefix, i), componentID, "reducer phase must not be empty")
		}
	}
}

func (v *indexVerifier) validateConformance(prefix, componentID string, proof ConformanceProof) {
	if strings.TrimSpace(proof.SchemaVersion) == "" {
		v.add(IssueMissingConformanceProof, prefix+".conformance.schemaVersion", componentID, "conformance proof schema version is required")
	} else if strings.TrimSpace(proof.SchemaVersion) != proof.SchemaVersion {
		v.add(IssueMissingConformanceProof, prefix+".conformance.schemaVersion", componentID, "conformance proof schema version must be canonical without surrounding whitespace")
	}
	if strings.TrimSpace(proof.Status) == "" {
		v.add(IssueMissingConformanceProof, prefix+".conformance.status", componentID, "conformance proof status is required")
	} else if strings.TrimSpace(proof.Status) != "passed" {
		v.add(IssueFailedConformanceProof, prefix+".conformance.status", componentID, "conformance proof status must be passed")
	}
	if strings.TrimSpace(proof.ProofURI) == "" {
		v.add(IssueMissingConformanceProof, prefix+".conformance.proofUri", componentID, "conformance proof URI is required")
	}
}

func normalizeSchemaVersion(version string) string {
	trimmed := strings.TrimSpace(version)
	if strings.HasPrefix(trimmed, "v") {
		return trimmed
	}
	return "v" + trimmed
}

func (v *indexVerifier) add(code IssueCode, field, componentID, message string) {
	v.issues = append(v.issues, Issue{
		Code:        code,
		Field:       field,
		ComponentID: componentID,
		Message:     message,
	})
}
