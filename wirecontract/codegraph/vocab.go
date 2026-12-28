// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package codegraph

// Store identifiers reported in response data.store.
const (
	StoreSQLite = "sqlite"
	StoreNeo4j  = "neo4j"
)

// Extractor identifiers describing how symbol and edge facts were produced.
const (
	ExtractorGoAST      = "go_ast"
	ExtractorTreeSitter = "tree_sitter"
	ExtractorLexical    = "lexical"
	ExtractorSCIP       = "scip"
)

// Risk level identifiers emitted by detect_changes.
const (
	RiskLow    = "low"
	RiskMedium = "medium"
	RiskHigh   = "high"
)

// File status identifiers emitted in ChangedFile.Status.
const (
	FileStatusAdded     = "added"
	FileStatusModified  = "modified"
	FileStatusDeleted   = "deleted"
	FileStatusRenamed   = "renamed"
	FileStatusUntracked = "untracked"
)

// Metadata constants emitted in response payloads.
const (
	FileListTruthExact = "exact"
	// #nosec G101 -- token-estimation method identifier, not a credential.
	TokenEstimateMethodBytesDiv4 = "bytes_div_4"
)

// Closed code-provenance ResolutionMethod vocabulary. Local SQLite mode admits only
// the four local methods; hosted Neo4j mode additionally admits SCIP and
// declared resolution provenance.
const (
	ResolutionSameFile        = "same_file"
	ResolutionImportBinding   = "import_binding"
	ResolutionScopeUniqueName = "scope_unique_name"
	ResolutionRepoUniqueName  = "repo_unique_name"
	ResolutionSCIP            = "scip"
	ResolutionDeclared        = "declared"
)

// Capability identifiers bound to truth.capability in local and hosted modes.
const (
	CapabilityLocalDetectChanges  = "localgraph.detect_changes"
	CapabilityLocalGetRepoMap     = "localgraph.get_repo_map"
	CapabilityHostedDetectChanges = "codegraph.detect_changes"
	CapabilityHostedGetRepoMap    = "codegraph.get_repo_map"
)

// Default and hard-limit bounds for detect_changes and get_repo_map requests.
const (
	DefaultDetectChangesMaxDepth = 3
	MaxDetectChangesDepth        = 6
	DefaultMaxCallersPerSymbol   = 15
	MaxCallersPerSymbol          = 50
	DefaultDetectChangesLimit    = 50
	MaxDetectChangesLimit        = 200
	MaxDetectChangesOffset       = 10000
	MaxFieldsCount               = 64

	DefaultRepoMapMaxHubs     = 20
	MaxRepoMapHubs            = 100
	DefaultRepoMapMaxClusters = 15
	MaxRepoMapClusters        = 100
	MinRepoMapMaxBytes        = 512
	DefaultRepoMapMaxBytes    = 6000
	MaxRepoMapBytes           = 6000
)

// IsLocalResolutionMethod reports whether method is one of the four closed
// Code-provenance resolution methods permitted in local SQLite mode.
func IsLocalResolutionMethod(method string) bool {
	switch method {
	case ResolutionSameFile,
		ResolutionImportBinding,
		ResolutionScopeUniqueName,
		ResolutionRepoUniqueName:
		return true
	default:
		return false
	}
}

// IsValidResolutionMethod reports whether method is a member of the closed
// Code-provenance resolution method vocabulary across local and hosted modes.
func IsValidResolutionMethod(method string) bool {
	if IsLocalResolutionMethod(method) {
		return true
	}
	switch method {
	case ResolutionSCIP, ResolutionDeclared:
		return true
	default:
		return false
	}
}
