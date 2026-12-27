// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package codegraph

import (
	"errors"
	"fmt"
)

// ErrInvalidData is returned (always wrapped with %w) when a response data
// payload violates the canonical wirecontract/codegraph wire contract.
var ErrInvalidData = errors.New("codegraph: invalid response data")

// ValidateDetectChangesData enforces wire-level response data invariants for
// detect_changes across local SQLite and hosted Neo4j modes, including
// non-nil required slices, store/risk/extractor/resolution vocabularies,
// pagination bounds, and local-mode restrictions against hosted-only fields.
func ValidateDetectChangesData(data DetectChangesData) error {
	if !isValidStore(data.Store) {
		return fmt.Errorf("%w: unsupported store %q", ErrInvalidData, data.Store)
	}
	if data.FileListTruth != FileListTruthExact {
		return fmt.Errorf("%w: file_list_truth %q must be %q", ErrInvalidData, data.FileListTruth, FileListTruthExact)
	}
	if !isValidRisk(data.Risk) {
		return fmt.Errorf("%w: unsupported risk %q", ErrInvalidData, data.Risk)
	}
	if err := validateGitRef("base_ref", data.BaseRef); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidData, err)
	}
	if err := validateDetectChangesSummary(data.Summary); err != nil {
		return err
	}
	if err := validateDetectChangesSlicesAndPaging(data); err != nil {
		return err
	}
	isLocal := data.Store == StoreSQLite
	if isLocal && (len(data.AffectedServices) > 0 || len(data.CrossRepoCallers) > 0) {
		return fmt.Errorf("%w: local sqlite store must not emit affected_services or cross_repo_callers", ErrInvalidData)
	}
	for i, cf := range data.ChangedFiles {
		if err := validateChangedFile(i, cf); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidData, err)
		}
		if cf.Ranges == nil {
			return fmt.Errorf("%w: changed_files[%d].ranges must not be nil", ErrInvalidData, i)
		}
	}
	for i, cs := range data.ChangedSymbols {
		if err := validateChangedSymbolImpact(i, cs, isLocal); err != nil {
			return err
		}
	}
	for i, sym := range data.AffectedTests {
		if err := validateSymbolRecord(fmt.Sprintf("affected_tests[%d]", i), sym, isLocal); err != nil {
			return err
		}
	}
	for i, hit := range data.CrossRepoCallers {
		if err := validateTraversalHit(fmt.Sprintf("cross_repo_callers[%d]", i), hit, false); err != nil {
			return err
		}
	}
	return nil
}

// ValidateRepoMapData enforces wire-level response data invariants for
// get_repo_map across local SQLite and hosted Neo4j modes, including non-nil
// required slices, byte_size 1..6000, token_estimate_method, and local-mode
// extractor restrictions.
func ValidateRepoMapData(data RepoMapData) error {
	if !isValidStore(data.Store) {
		return fmt.Errorf("%w: unsupported store %q", ErrInvalidData, data.Store)
	}
	if data.FileCount < 0 || data.NodeCount < 0 || data.EdgeCount < 0 {
		return fmt.Errorf("%w: counts must be non-negative", ErrInvalidData)
	}
	if data.Hubs == nil {
		return fmt.Errorf("%w: hubs must not be nil", ErrInvalidData)
	}
	if data.Clusters == nil {
		return fmt.Errorf("%w: clusters must not be nil", ErrInvalidData)
	}
	if data.ByteSize < 1 || data.ByteSize > MaxRepoMapBytes {
		return fmt.Errorf("%w: byte_size %d out of range [1, %d]", ErrInvalidData, data.ByteSize, MaxRepoMapBytes)
	}
	if data.EstimatedTokens < 0 {
		return fmt.Errorf("%w: estimated_tokens %d must be non-negative", ErrInvalidData, data.EstimatedTokens)
	}
	if data.TokenEstimateMethod != TokenEstimateMethodBytesDiv4 {
		return fmt.Errorf("%w: token_estimate_method %q must be %q", ErrInvalidData, data.TokenEstimateMethod, TokenEstimateMethodBytesDiv4)
	}
	isLocal := data.Store == StoreSQLite
	for i, h := range data.Hubs {
		if h.StartLine < 1 || h.InDegree < 0 || h.OutDegree < 0 {
			return fmt.Errorf("%w: hubs[%d] has invalid line or degree bounds", ErrInvalidData, i)
		}
		if h.Extractor != "" && !isValidExtractor(h.Extractor, isLocal) {
			return fmt.Errorf("%w: hubs[%d].extractor %q invalid for store %q", ErrInvalidData, i, h.Extractor, data.Store)
		}
	}
	for i, c := range data.Clusters {
		if c.FileCount < 0 || c.SymbolCount < 0 || c.IncomingRefs < 0 {
			return fmt.Errorf("%w: clusters[%d] counts must be non-negative", ErrInvalidData, i)
		}
		if c.Languages == nil || c.TopSymbols == nil {
			return fmt.Errorf("%w: clusters[%d].languages and top_symbols must not be nil", ErrInvalidData, i)
		}
	}
	return nil
}

func validateDetectChangesSummary(s DetectChangesSummary) error {
	if s.ChangedFilesCount < 0 ||
		s.ChangedSymbolsCount < 0 ||
		s.DirectCallersCount < 0 ||
		s.TotalCallersCount < 0 ||
		s.AffectedTestsCount < 0 ||
		s.ExportedTouched < 0 ||
		s.CrossModuleCallers < 0 {
		return fmt.Errorf("%w: summary counters must be non-negative", ErrInvalidData)
	}
	return nil
}

func validateDetectChangesSlicesAndPaging(data DetectChangesData) error {
	if data.RiskReasons == nil {
		return fmt.Errorf("%w: risk_reasons must not be nil", ErrInvalidData)
	}
	if data.ChangedFiles == nil {
		return fmt.Errorf("%w: changed_files must not be nil", ErrInvalidData)
	}
	if data.ChangedSymbols == nil {
		return fmt.Errorf("%w: changed_symbols must not be nil", ErrInvalidData)
	}
	if data.AffectedTests == nil {
		return fmt.Errorf("%w: affected_tests must not be nil", ErrInvalidData)
	}
	if data.Count < 0 || data.Total < 0 || data.Limit < 1 || data.Offset < 0 {
		return fmt.Errorf("%w: invalid pagination counts (count=%d total=%d limit=%d offset=%d)", ErrInvalidData, data.Count, data.Total, data.Limit, data.Offset)
	}
	if data.NextOffset != nil && *data.NextOffset < 1 {
		return fmt.Errorf("%w: next_offset %d must be >= 1", ErrInvalidData, *data.NextOffset)
	}
	return nil
}

func validateChangedSymbolImpact(idx int, cs ChangedSymbolImpact, isLocal bool) error {
	if err := validateSymbolRecord(fmt.Sprintf("changed_symbols[%d].symbol", idx), cs.Symbol, isLocal); err != nil {
		return err
	}
	if cs.Callers == nil {
		return fmt.Errorf("%w: changed_symbols[%d].callers must not be nil", ErrInvalidData, idx)
	}
	if cs.AffectedTests == nil {
		return fmt.Errorf("%w: changed_symbols[%d].affected_tests must not be nil", ErrInvalidData, idx)
	}
	if cs.TotalCallers < 0 {
		return fmt.Errorf("%w: changed_symbols[%d].total_callers must be non-negative", ErrInvalidData, idx)
	}
	for j, hit := range cs.Callers {
		if err := validateTraversalHit(fmt.Sprintf("changed_symbols[%d].callers[%d]", idx, j), hit, isLocal); err != nil {
			return err
		}
	}
	for j, hit := range cs.AffectedTests {
		if err := validateTraversalHit(fmt.Sprintf("changed_symbols[%d].affected_tests[%d]", idx, j), hit, isLocal); err != nil {
			return err
		}
	}
	return nil
}

func validateSymbolRecord(prefix string, sym SymbolRecord, isLocal bool) error {
	if !isValidExtractor(sym.Extractor, isLocal) {
		return fmt.Errorf("%w: %s.extractor %q invalid for mode", ErrInvalidData, prefix, sym.Extractor)
	}
	if sym.StartLine < 1 || sym.EndLine < 1 {
		return fmt.Errorf("%w: %s lines must be >= 1", ErrInvalidData, prefix)
	}
	return nil
}

func validateTraversalHit(prefix string, hit TraversalHit, isLocal bool) error {
	if err := validateSymbolRecord(prefix+".symbol", hit.Symbol, isLocal); err != nil {
		return err
	}
	if hit.Depth < 1 || hit.CallLine < 0 {
		return fmt.Errorf("%w: %s invalid depth=%d or call_line=%d", ErrInvalidData, prefix, hit.Depth, hit.CallLine)
	}
	if isLocal {
		if !IsLocalResolutionMethod(hit.ResolutionMethod) {
			return fmt.Errorf("%w: %s.resolution_method %q not permitted in local sqlite mode", ErrInvalidData, prefix, hit.ResolutionMethod)
		}
		return nil
	}
	if !IsValidResolutionMethod(hit.ResolutionMethod) {
		return fmt.Errorf("%w: %s.resolution_method %q unsupported", ErrInvalidData, prefix, hit.ResolutionMethod)
	}
	return nil
}

func isValidStore(store string) bool {
	return store == StoreSQLite || store == StoreNeo4j
}

func isValidRisk(risk string) bool {
	return risk == RiskLow || risk == RiskMedium || risk == RiskHigh
}

func isValidExtractor(extractor string, isLocal bool) bool {
	switch extractor {
	case ExtractorGoAST, ExtractorTreeSitter, ExtractorLexical:
		return true
	case ExtractorSCIP:
		return !isLocal
	default:
		return false
	}
}
