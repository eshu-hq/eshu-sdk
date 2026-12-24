// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package querycontract

import (
	"context"
	"time"
)

// GraphQuery is the read-only graph traversal surface used by query
// handlers. Implementations must permit concurrent Run calls; callers must
// never share a session.
type GraphQuery interface {
	Run(context.Context, string, map[string]any) ([]map[string]any, error)
	RunSingle(context.Context, string, map[string]any) (map[string]any, error)
}

// ContentStore is the relational content-query surface used by read
// handlers.
type ContentStore interface {
	GetFileContent(ctx context.Context, repoID, relativePath string) (*FileContent, error)
	GetFileLines(ctx context.Context, repoID, relativePath string, startLine, endLine int) (*FileContent, error)
	GetEntityContent(ctx context.Context, entityID string) (*EntityContent, error)
	SearchFileContent(ctx context.Context, repoID, pattern string, limit int) ([]FileContent, error)
	SearchFileContentAnyRepo(ctx context.Context, pattern string, limit int) ([]FileContent, error)
	SearchFileContentAnyRepoExactCase(ctx context.Context, pattern string, limit int) ([]FileContent, error)
	SearchEntityContent(ctx context.Context, repoID, pattern string, limit int) ([]EntityContent, error)
	SearchEntityContentAnyRepo(ctx context.Context, pattern string, limit int) ([]EntityContent, error)
	// SearchCodeCandidates applies repository, language, and exact-name
	// filters before limiting each name and source candidate page.
	SearchCodeCandidates(ctx context.Context, repoID, pattern, language string, limit int, exact bool) (nameMatches, sourceMatches []EntityContent, err error)
	SearchEntitiesByName(ctx context.Context, repoID, entityType, name string, limit int) ([]EntityContent, error)
	SearchEntitiesByNameAnyRepo(ctx context.Context, entityType, name string, limit int) ([]EntityContent, error)
	// SearchEntitiesByExactName and SearchEntitiesByExactNameAnyRepo are the
	// exact-name twins of the substring reads above: a caller that wants the
	// one symbol it named cannot get it from the substring read, whose LIMIT
	// page can fill with near-misses and omit the exact match.
	SearchEntitiesByExactName(ctx context.Context, repoID, entityType, name string, limit int) ([]EntityContent, error)
	SearchEntitiesByExactNameAnyRepo(ctx context.Context, entityType, name string, limit int) ([]EntityContent, error)
	SearchEntitiesReferencingComponent(ctx context.Context, repoID, componentName string, limit int) ([]EntityContent, error)
	ListRepoFiles(ctx context.Context, repoID string, limit int) ([]FileContent, error)
	// NonBlankRepoFilePaths returns the subset of relativePaths whose
	// stored content is not blank. A path with no stored row is absent from
	// the result. Callers pass a bounded set.
	NonBlankRepoFilePaths(ctx context.Context, repoID string, relativePaths []string) ([]string, error)
	// GetFileContents returns the stored row for each of relativePaths in
	// one statement. A path with no stored row is absent, a repeated path
	// yields one row, and the result order is unspecified. An empty input
	// issues no statement.
	GetFileContents(ctx context.Context, repoID string, relativePaths []string) ([]FileContent, error)
	ListRepoEntities(ctx context.Context, repoID string, limit int) ([]EntityContent, error)
	ListRepoEntitiesByType(ctx context.Context, repoID, entityType string, limit int) ([]EntityContent, error)
	// ListRepoEntitiesByTypes returns entities filtered to a SET of
	// entity_type values in one query, so the LIMIT bounds the combined
	// type-filtered set.
	ListRepoEntitiesByTypes(ctx context.Context, repoID string, entityTypes []string, limit int) ([]EntityContent, error)
	ListRepoEntitiesByPaths(ctx context.Context, repoID string, relativePaths []string, limit int) ([]EntityContent, error)
	// ListRepoEntitiesByIDs hydrates the wide EntityContent rows for a
	// bounded entity-ID set.
	ListRepoEntitiesByIDs(ctx context.Context, repoID string, entityIDs []string, limit int) ([]EntityContent, error)
	// ListRepoEntitiesByKeys fetches at most two rows for each unique exact
	// repository-local key, so callers can detect ambiguous metadata
	// matches. Inputs are bounded to MaxEntityContentKeys unique keys.
	ListRepoEntitiesByKeys(ctx context.Context, repoID string, keys []EntityContentKey) ([]EntityContent, error)
	// ListRepoK8sSelectCandidates returns the narrow matcher projection
	// instead of hydrating EntityContent for the candidate scan.
	ListRepoK8sSelectCandidates(ctx context.Context, repoID string, limit int) ([]K8sSelectCandidate, error)
	SearchEntitiesByLanguageAndType(ctx context.Context, repoID, language, entityType, query string, limit int) ([]EntityContent, error)
	ListFrameworkRoutes(ctx context.Context, repoID string) ([]FrameworkRouteEvidence, error)
	RepositoryCoverage(ctx context.Context, repoID string) (RepositoryContentCoverage, error)
	// The language-aggregate reads below aggregate over content_files.
	// allScopes selects the admin/all-scopes path (no row filtering). When
	// allScopes is false, rows MUST be restricted to
	// allowedRepositoryIDs/allowedScopeIDs so a scoped caller never observes
	// another tenant's coverage.
	CountRepositoriesByLanguage(
		ctx context.Context,
		languages []string,
		allScopes bool,
		allowedRepositoryIDs []string,
		allowedScopeIDs []string,
	) (RepositoryLanguageAggregate, error)
	ListRepositoriesByLanguage(
		ctx context.Context,
		languages []string,
		limit int,
		offset int,
		allScopes bool,
		allowedRepositoryIDs []string,
		allowedScopeIDs []string,
	) ([]RepositoryLanguageRepository, error)
	// ReadRepositoriesByLanguage returns the whole-family aggregate and one
	// bounded repository page from the same content-index snapshot.
	ReadRepositoriesByLanguage(
		ctx context.Context,
		languages []string,
		limit int,
		offset int,
		allScopes bool,
		allowedRepositoryIDs []string,
		allowedScopeIDs []string,
	) (RepositoryLanguageAggregate, []RepositoryLanguageRepository, error)
	RepositoryLanguageInventory(
		ctx context.Context,
		limit int,
		offset int,
		allScopes bool,
		allowedRepositoryIDs []string,
		allowedScopeIDs []string,
	) ([]RepositoryLanguageInventoryRow, error)
	ListRepositories(ctx context.Context) ([]RepositoryCatalogEntry, error)
	MatchRepositories(ctx context.Context, selector string) ([]RepositoryCatalogEntry, error)
	// MatchRepositoriesByIDs returns the catalog entries named by any of
	// ids. Callers bound the id set before reading.
	MatchRepositoriesByIDs(ctx context.Context, ids []string) ([]RepositoryCatalogEntry, error)
	ResolveRepository(ctx context.Context, selector string) (*RepositoryCatalogEntry, error)
}

// RepositoryContextCoverageReadModelStore is an optional narrow
// file-summary read for repository context. It returns only FileCount and
// Languages in the RepositoryContentCoverage value; callers must not treat
// its entity fields as populated.
type RepositoryContextCoverageReadModelStore interface {
	RepositoryContextCoverage(ctx context.Context, repoID string) (RepositoryContentCoverage, error)
}

// RepositoryFilesIndexedAtReadModelStore is an optional narrow read of the
// newest content_files.indexed_at for one repository. It returns the zero
// time when the repository has no indexed files.
type RepositoryFilesIndexedAtReadModelStore interface {
	RepositoryFilesLastIndexedAt(ctx context.Context, repoID string) (time.Time, error)
}
