// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package codegraph

// LineRange is a 1-based inclusive source line interval.
type LineRange struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// ChangedFile represents one diffed file and its changed line ranges.
type ChangedFile struct {
	Path   string      `json:"path"`
	Status string      `json:"status"`
	Ranges []LineRange `json:"ranges"`
}

// SymbolRecord represents one indexed code symbol node.
type SymbolRecord struct {
	UID         string `json:"uid"`
	Path        string `json:"path"`
	Name        string `json:"name"`
	Qualified   string `json:"qualified"`
	Kind        string `json:"kind"`
	Language    string `json:"language"`
	Extractor   string `json:"extractor"`
	Exported    bool   `json:"exported"`
	IsTest      bool   `json:"is_test"`
	StartLine   int    `json:"start_line"`
	EndLine     int    `json:"end_line"`
	Signature   string `json:"signature,omitempty"`
	Receiver    string `json:"receiver,omitempty"`
	ModulePath  string `json:"module_path,omitempty"`
	ContentHash string `json:"content_hash,omitempty"`
	RepoID      string `json:"repo_id,omitempty"`
}

// TraversalHit is one caller or callee discovered by a bounded graph traversal.
type TraversalHit struct {
	Symbol           SymbolRecord `json:"symbol"`
	Depth            int          `json:"depth"`
	ResolutionMethod string       `json:"resolution_method"`
	CallLine         int          `json:"call_line,omitempty"`
}

// ChangedSymbolImpact pairs one modified enclosing symbol with its callers and tests.
type ChangedSymbolImpact struct {
	Symbol           SymbolRecord   `json:"symbol"`
	Callers          []TraversalHit `json:"callers"`
	AffectedTests    []TraversalHit `json:"affected_tests"`
	TotalCallers     int            `json:"total_callers"`
	CallersTruncated bool           `json:"callers_truncated,omitempty"`
}

// DetectChangesSummary aggregates blast-radius counts for detect_changes.
type DetectChangesSummary struct {
	ChangedFilesCount   int `json:"changed_files_count"`
	ChangedSymbolsCount int `json:"changed_symbols_count"`
	DirectCallersCount  int `json:"direct_callers_count"`
	TotalCallersCount   int `json:"total_callers_count"`
	AffectedTestsCount  int `json:"affected_tests_count"`
	ExportedTouched     int `json:"exported_touched"`
	CrossModuleCallers  int `json:"cross_module_callers"`
}

// DetectChangesRequest specifies parameters for detect_changes.
type DetectChangesRequest struct {
	BaseRef             string        `json:"base_ref,omitempty"`
	Staged              bool          `json:"staged,omitempty"`
	IncludeUntracked    bool          `json:"include_untracked,omitempty"`
	MaxDepth            int           `json:"max_depth,omitempty"`
	MaxCallersPerSymbol int           `json:"max_callers_per_symbol,omitempty"`
	Limit               int           `json:"limit,omitempty"`
	Offset              int           `json:"offset,omitempty"`
	Fields              []string      `json:"fields,omitempty"`
	RepoID              string        `json:"repo_id,omitempty"`
	ChangedFiles        []ChangedFile `json:"changed_files,omitempty"`
	CommitRange         string        `json:"commit_range,omitempty"`
}

// DetectChangesData is the canonical response payload for detect_changes.
type DetectChangesData struct {
	Store            string                `json:"store"`
	FileListTruth    string                `json:"file_list_truth"`
	BaseRef          string                `json:"base_ref,omitempty"`
	Staged           bool                  `json:"staged"`
	Risk             string                `json:"risk"`
	RiskReasons      []string              `json:"risk_reasons"`
	Summary          DetectChangesSummary  `json:"summary"`
	ChangedFiles     []ChangedFile         `json:"changed_files"`
	ChangedSymbols   []ChangedSymbolImpact `json:"changed_symbols"`
	AffectedTests    []SymbolRecord        `json:"affected_tests"`
	Count            int                   `json:"count"`
	Total            int                   `json:"total"`
	Limit            int                   `json:"limit"`
	Offset           int                   `json:"offset"`
	Truncated        bool                  `json:"truncated"`
	NextOffset       *int                  `json:"next_offset,omitempty"`
	AffectedServices []string              `json:"affected_services,omitempty"`
	CrossRepoCallers []TraversalHit        `json:"cross_repo_callers,omitempty"`
}

// RepoMapRequest specifies parameters for get_repo_map.
type RepoMapRequest struct {
	MaxHubs     int      `json:"max_hubs,omitempty"`
	MaxClusters int      `json:"max_clusters,omitempty"`
	MaxBytes    int      `json:"max_bytes,omitempty"`
	Fields      []string `json:"fields,omitempty"`
	RepoID      string   `json:"repo_id,omitempty"`
}

// RepoMapHub is a compact high-fan-in hub entry inside get_repo_map.
type RepoMapHub struct {
	UID       string `json:"uid"`
	Name      string `json:"name"`
	Qualified string `json:"qualified,omitempty"`
	Kind      string `json:"kind"`
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
	InDegree  int    `json:"in_degree"`
	OutDegree int    `json:"out_degree"`
	Language  string `json:"language,omitempty"`
	Extractor string `json:"extractor,omitempty"`
}

// ModuleCluster describes one cohesive directory/module summary for get_repo_map.
type ModuleCluster struct {
	ModulePath   string   `json:"module_path"`
	FileCount    int      `json:"file_count"`
	SymbolCount  int      `json:"symbol_count"`
	Languages    []string `json:"languages"`
	TopSymbols   []string `json:"top_symbols"`
	ImportsOut   []string `json:"imports_out,omitempty"`
	IncomingRefs int      `json:"incoming_refs"`
}

// RepoMapData is the canonical response payload for get_repo_map.
type RepoMapData struct {
	Store               string          `json:"store"`
	WorktreeRoot        string          `json:"worktree_root,omitempty"`
	FileCount           int             `json:"file_count"`
	NodeCount           int             `json:"node_count"`
	EdgeCount           int             `json:"edge_count"`
	Languages           []string        `json:"languages,omitempty"`
	Hubs                []RepoMapHub    `json:"hubs"`
	Clusters            []ModuleCluster `json:"clusters"`
	ByteSize            int             `json:"byte_size"`
	EstimatedTokens     int             `json:"estimated_tokens"`
	TokenEstimateMethod string          `json:"token_estimate_method"`
}
