// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package codegraph

import (
	"errors"
	"fmt"
	"strings"

	"github.com/eshu-hq/eshu-sdk/wirecontract"
)

// Typed sentinel errors returned by codegraph validators (always wrapped with %w).
var (
	ErrInvalidArgument = errors.New("codegraph: invalid argument")
	ErrInvalidTruth    = errors.New("codegraph: invalid truth envelope")
)

// ValidateDetectChangesRequest checks request parameter bounds and changed-file
// entries. Zero values for optional integer fields denote server defaults and
// are omitted on the wire via omitempty (explicit 0 on the wire is rejected by
// the Draft 2020-12 schema's minimum: 1 constraint).
func ValidateDetectChangesRequest(req DetectChangesRequest) error {
	if req.MaxDepth < 0 || req.MaxDepth > MaxDetectChangesDepth {
		return fmt.Errorf("%w: max_depth %d out of range [0, %d]", ErrInvalidArgument, req.MaxDepth, MaxDetectChangesDepth)
	}
	if req.MaxCallersPerSymbol < 0 || req.MaxCallersPerSymbol > MaxCallersPerSymbol {
		return fmt.Errorf("%w: max_callers_per_symbol %d out of range [0, %d]", ErrInvalidArgument, req.MaxCallersPerSymbol, MaxCallersPerSymbol)
	}
	if req.Limit < 0 || req.Limit > MaxDetectChangesLimit {
		return fmt.Errorf("%w: limit %d out of range [0, %d]", ErrInvalidArgument, req.Limit, MaxDetectChangesLimit)
	}
	if req.Offset < 0 || req.Offset > MaxDetectChangesOffset {
		return fmt.Errorf("%w: offset %d out of range [0, %d]", ErrInvalidArgument, req.Offset, MaxDetectChangesOffset)
	}
	if err := validateGitRef("base_ref", req.BaseRef); err != nil {
		return err
	}
	if err := validateGitRef("commit_range", req.CommitRange); err != nil {
		return err
	}
	if err := validateFields(req.Fields); err != nil {
		return err
	}
	for i, cf := range req.ChangedFiles {
		if err := validateChangedFile(i, cf); err != nil {
			return err
		}
	}
	return nil
}

// ValidateRepoMapRequest checks request parameter bounds for get_repo_map.
// Zero values for optional integer fields denote server defaults.
func ValidateRepoMapRequest(req RepoMapRequest) error {
	if req.MaxHubs < 0 || req.MaxHubs > MaxRepoMapHubs {
		return fmt.Errorf("%w: max_hubs %d out of range [0, %d]", ErrInvalidArgument, req.MaxHubs, MaxRepoMapHubs)
	}
	if req.MaxClusters < 0 || req.MaxClusters > MaxRepoMapClusters {
		return fmt.Errorf("%w: max_clusters %d out of range [0, %d]", ErrInvalidArgument, req.MaxClusters, MaxRepoMapClusters)
	}
	if req.MaxBytes != 0 && (req.MaxBytes < MinRepoMapMaxBytes || req.MaxBytes > MaxRepoMapBytes) {
		return fmt.Errorf("%w: max_bytes %d out of range [%d, %d]", ErrInvalidArgument, req.MaxBytes, MinRepoMapMaxBytes, MaxRepoMapBytes)
	}
	return validateFields(req.Fields)
}

// ValidateDetectChangesTruth enforces mode-conditional truth invariants for
// detect_changes across local SQLite and hosted Neo4j modes.
func ValidateDetectChangesTruth(truth *wirecontract.TruthEnvelope, store string) error {
	return validateTruth(truth, store, CapabilityLocalDetectChanges, CapabilityHostedDetectChanges)
}

// ValidateRepoMapTruth enforces mode-conditional truth invariants for
// get_repo_map across local SQLite and hosted Neo4j modes.
func ValidateRepoMapTruth(truth *wirecontract.TruthEnvelope, store string) error {
	return validateTruth(truth, store, CapabilityLocalGetRepoMap, CapabilityHostedGetRepoMap)
}

func validateGitRef(field, value string) error {
	if value == "" {
		return nil
	}
	if strings.HasPrefix(value, "-") {
		return fmt.Errorf("%w: %s must not start with '-'", ErrInvalidArgument, field)
	}
	for _, r := range value {
		if r <= 0x20 || r == 0x7f {
			return fmt.Errorf("%w: %s contains disallowed whitespace or control character", ErrInvalidArgument, field)
		}
	}
	return nil
}

func validateFields(fields []string) error {
	if len(fields) > MaxFieldsCount {
		return fmt.Errorf("%w: fields count %d exceeds maximum %d", ErrInvalidArgument, len(fields), MaxFieldsCount)
	}
	for i, f := range fields {
		if strings.TrimSpace(f) == "" {
			return fmt.Errorf("%w: fields[%d] must not be blank", ErrInvalidArgument, i)
		}
	}
	return nil
}

func validateChangedFile(index int, cf ChangedFile) error {
	if strings.TrimSpace(cf.Path) == "" {
		return fmt.Errorf("%w: changed_files[%d].path must not be empty", ErrInvalidArgument, index)
	}
	switch cf.Status {
	case FileStatusAdded, FileStatusModified, FileStatusDeleted, FileStatusRenamed, FileStatusUntracked:
	default:
		return fmt.Errorf("%w: changed_files[%d].status %q is invalid", ErrInvalidArgument, index, cf.Status)
	}
	for j, r := range cf.Ranges {
		if r.Start < 1 || r.End < 1 || r.End < r.Start {
			return fmt.Errorf("%w: changed_files[%d].ranges[%d] (%d..%d) is invalid", ErrInvalidArgument, index, j, r.Start, r.End)
		}
	}
	return nil
}

func validateTruth(truth *wirecontract.TruthEnvelope, store, localCap, hostedCap string) error {
	if truth == nil {
		return fmt.Errorf("%w: truth envelope must not be nil", ErrInvalidTruth)
	}
	if err := validateFreshness(truth.Freshness); err != nil {
		return err
	}
	if store != StoreSQLite && store != StoreNeo4j {
		return fmt.Errorf("%w: unsupported store %q", ErrInvalidTruth, store)
	}

	isLocal := store == StoreSQLite || truth.Profile == wirecontract.ProfileLocalLightweight
	if isLocal {
		return validateLocalTruth(truth, store, localCap)
	}
	return validateHostedTruth(truth, hostedCap)
}

func validateLocalTruth(truth *wirecontract.TruthEnvelope, store, localCap string) error {
	if store != StoreSQLite {
		return fmt.Errorf("%w: profile %q is incompatible with store %q", ErrInvalidTruth, truth.Profile, store)
	}
	if truth.Profile != wirecontract.ProfileLocalLightweight {
		return fmt.Errorf("%w: local sqlite mode requires profile %q, got %q", ErrInvalidTruth, wirecontract.ProfileLocalLightweight, truth.Profile)
	}
	if truth.Backend != "" {
		return fmt.Errorf("%w: local sqlite mode must omit truth.backend, got %q", ErrInvalidTruth, truth.Backend)
	}
	if truth.Capability != localCap {
		return fmt.Errorf("%w: local sqlite mode requires capability %q, got %q", ErrInvalidTruth, localCap, truth.Capability)
	}
	switch truth.Level {
	case wirecontract.TruthLevelDerived, wirecontract.TruthLevelPartial, wirecontract.TruthLevelFallback:
	default:
		return fmt.Errorf("%w: local sqlite mode forbids truth.level %q", ErrInvalidTruth, truth.Level)
	}
	switch truth.Basis {
	case wirecontract.TruthBasisSemanticFacts, wirecontract.TruthBasisContentIndex, wirecontract.TruthBasisHybrid:
	default:
		return fmt.Errorf("%w: local sqlite mode forbids truth.basis %q", ErrInvalidTruth, truth.Basis)
	}
	return nil
}

func validateHostedTruth(truth *wirecontract.TruthEnvelope, hostedCap string) error {
	switch truth.Profile {
	case wirecontract.ProfileProduction, wirecontract.ProfileLocalAuthoritative, wirecontract.ProfileLocalFullStack:
	default:
		return fmt.Errorf("%w: hosted neo4j mode forbids profile %q", ErrInvalidTruth, truth.Profile)
	}
	if truth.Capability != hostedCap {
		return fmt.Errorf("%w: hosted neo4j mode requires capability %q, got %q", ErrInvalidTruth, hostedCap, truth.Capability)
	}
	switch truth.Level {
	case wirecontract.TruthLevelExact, wirecontract.TruthLevelDerived, wirecontract.TruthLevelPartial, wirecontract.TruthLevelFallback:
	default:
		return fmt.Errorf("%w: hosted neo4j mode forbids truth.level %q", ErrInvalidTruth, truth.Level)
	}
	switch truth.Basis {
	case wirecontract.TruthBasisAuthoritativeGraph, wirecontract.TruthBasisSemanticFacts, wirecontract.TruthBasisContentIndex, wirecontract.TruthBasisHybrid:
	default:
		return fmt.Errorf("%w: hosted neo4j mode forbids truth.basis %q", ErrInvalidTruth, truth.Basis)
	}
	if truth.Backend != "" && truth.Backend != wirecontract.GraphBackendNeo4j {
		return fmt.Errorf("%w: hosted neo4j mode forbids truth.backend %q", ErrInvalidTruth, truth.Backend)
	}
	return nil
}

func validateFreshness(f wirecontract.TruthFreshness) error {
	switch f.State {
	case wirecontract.FreshnessFresh, wirecontract.FreshnessStale, wirecontract.FreshnessBuilding, wirecontract.FreshnessUnavailable:
	default:
		return fmt.Errorf("%w: invalid freshness.state %q", ErrInvalidTruth, f.State)
	}
	if f.State == wirecontract.FreshnessFresh && f.Cause != "" {
		return fmt.Errorf("%w: freshness.state %q must not carry freshness.cause %q", ErrInvalidTruth, f.State, f.Cause)
	}
	if f.Cause != "" && !wirecontract.ValidFreshnessCause(f.Cause) {
		return fmt.Errorf("%w: invalid freshness.cause %q", ErrInvalidTruth, f.Cause)
	}
	return nil
}
