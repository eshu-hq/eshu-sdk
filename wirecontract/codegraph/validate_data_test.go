// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package codegraph

import (
	"errors"
	"testing"
)

func validLocalDetectChangesData() DetectChangesData {
	sym := SymbolRecord{
		UID: "a.go:function:Foo", Path: "a.go", Name: "Foo", Qualified: "a.Foo",
		Kind: "function", Language: "go", Extractor: ExtractorGoAST,
		StartLine: 1, EndLine: 5,
	}
	hit := TraversalHit{Symbol: sym, Depth: 1, ResolutionMethod: ResolutionSameFile, CallLine: 3}
	return DetectChangesData{
		Store:         StoreSQLite,
		FileListTruth: FileListTruthExact,
		Risk:          RiskLow,
		RiskReasons:   []string{},
		ChangedFiles:  []ChangedFile{{Path: "a.go", Status: FileStatusModified, Ranges: []LineRange{{Start: 1, End: 2}}}},
		ChangedSymbols: []ChangedSymbolImpact{{
			Symbol:        sym,
			Callers:       []TraversalHit{hit},
			AffectedTests: []TraversalHit{hit},
			TotalCallers:  1,
		}},
		AffectedTests: []SymbolRecord{sym},
		Count:         1,
		Total:         1,
		Limit:         50,
		Offset:        0,
	}
}

func validLocalRepoMapData() RepoMapData {
	return RepoMapData{
		Store:     StoreSQLite,
		FileCount: 2,
		NodeCount: 4,
		EdgeCount: 2,
		Hubs: []RepoMapHub{{
			UID: "a.go:function:Foo", Name: "Foo", Kind: "function", Path: "a.go",
			StartLine: 1, InDegree: 1, OutDegree: 0, Extractor: ExtractorTreeSitter,
		}},
		Clusters: []ModuleCluster{{
			ModulePath: "pkg", FileCount: 2, SymbolCount: 4,
			Languages: []string{"go"}, TopSymbols: []string{"Foo"}, IncomingRefs: 1,
		}},
		ByteSize:            600,
		EstimatedTokens:     150,
		TokenEstimateMethod: TokenEstimateMethodBytesDiv4,
	}
}

func TestValidateDetectChangesData(t *testing.T) {
	t.Parallel()

	if err := ValidateDetectChangesData(validLocalDetectChangesData()); err != nil {
		t.Fatalf("valid local data rejected: %v", err)
	}

	hosted := validLocalDetectChangesData()
	hosted.Store = StoreNeo4j
	hosted.AffectedServices = []string{"payments"}
	hosted.ChangedSymbols[0].Symbol.Extractor = ExtractorSCIP
	hosted.ChangedSymbols[0].Callers[0].ResolutionMethod = ResolutionSCIP
	hosted.CrossRepoCallers = []TraversalHit{{
		Symbol: hosted.ChangedSymbols[0].Symbol, Depth: 1, ResolutionMethod: ResolutionDeclared,
	}}
	next := 10
	hosted.NextOffset = &next
	if err := ValidateDetectChangesData(hosted); err != nil {
		t.Fatalf("valid hosted data rejected: %v", err)
	}

	zero := 0
	cases := []struct {
		name   string
		mutate func(*DetectChangesData)
	}{
		{"bad store", func(d *DetectChangesData) { d.Store = "postgres" }},
		{"bad file_list_truth", func(d *DetectChangesData) { d.FileListTruth = "derived" }},
		{"bad risk", func(d *DetectChangesData) { d.Risk = "critical" }},
		{"leading dash base_ref", func(d *DetectChangesData) { d.BaseRef = "--exec=id" }},
		{"control char base_ref", func(d *DetectChangesData) { d.BaseRef = "main\n" }},
		{"negative summary changed_files_count", func(d *DetectChangesData) { d.Summary.ChangedFilesCount = -1 }},
		{"negative summary cross_module_callers", func(d *DetectChangesData) { d.Summary.CrossModuleCallers = -1 }},
		{"nil risk_reasons", func(d *DetectChangesData) { d.RiskReasons = nil }},
		{"nil changed_files", func(d *DetectChangesData) { d.ChangedFiles = nil }},
		{"nil changed_symbols", func(d *DetectChangesData) { d.ChangedSymbols = nil }},
		{"nil affected_tests", func(d *DetectChangesData) { d.AffectedTests = nil }},
		{"bad limit", func(d *DetectChangesData) { d.Limit = 0 }},
		{"zero next_offset", func(d *DetectChangesData) { d.NextOffset = &zero }},
		{"local affected_services", func(d *DetectChangesData) { d.AffectedServices = []string{"svc"} }},
		{"local cross_repo_callers", func(d *DetectChangesData) { d.CrossRepoCallers = d.ChangedSymbols[0].Callers }},
		{"bad changed_file", func(d *DetectChangesData) { d.ChangedFiles[0].Path = "" }},
		{"nil changed_file ranges", func(d *DetectChangesData) { d.ChangedFiles[0].Ranges = nil }},
		{"local scip symbol extractor", func(d *DetectChangesData) { d.ChangedSymbols[0].Symbol.Extractor = ExtractorSCIP }},
		{"unknown symbol extractor", func(d *DetectChangesData) { d.ChangedSymbols[0].Symbol.Extractor = "bogus" }},
		{"bad symbol line", func(d *DetectChangesData) { d.ChangedSymbols[0].Symbol.StartLine = 0 }},
		{"nil callers", func(d *DetectChangesData) { d.ChangedSymbols[0].Callers = nil }},
		{"nil affected_tests on symbol", func(d *DetectChangesData) { d.ChangedSymbols[0].AffectedTests = nil }},
		{"negative total_callers", func(d *DetectChangesData) { d.ChangedSymbols[0].TotalCallers = -1 }},
		{"local scip resolution_method", func(d *DetectChangesData) { d.ChangedSymbols[0].Callers[0].ResolutionMethod = ResolutionSCIP }},
		{"bad caller depth", func(d *DetectChangesData) { d.ChangedSymbols[0].Callers[0].Depth = 0 }},
		{"bad affected_tests hit", func(d *DetectChangesData) { d.ChangedSymbols[0].AffectedTests[0].ResolutionMethod = ResolutionDeclared }},
		{"bad top affected_tests extractor", func(d *DetectChangesData) { d.AffectedTests[0].Extractor = ExtractorSCIP }},
		{"hosted bad cross_repo resolution", func(d *DetectChangesData) {
			d.Store = StoreNeo4j
			d.CrossRepoCallers = []TraversalHit{{Symbol: d.ChangedSymbols[0].Symbol, Depth: 1, ResolutionMethod: "unspecified"}}
		}},
		{"hosted bad cross_repo symbol", func(d *DetectChangesData) {
			d.Store = StoreNeo4j
			badSym := d.ChangedSymbols[0].Symbol
			badSym.EndLine = 0
			d.CrossRepoCallers = []TraversalHit{{Symbol: badSym, Depth: 1, ResolutionMethod: ResolutionSCIP}}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := validLocalDetectChangesData()
			tc.mutate(&d)
			err := ValidateDetectChangesData(d)
			if !errors.Is(err, ErrInvalidData) {
				t.Fatalf("ValidateDetectChangesData() = %v, want wrapped ErrInvalidData", err)
			}
		})
	}
}

func TestValidateRepoMapData(t *testing.T) {
	t.Parallel()

	if err := ValidateRepoMapData(validLocalRepoMapData()); err != nil {
		t.Fatalf("valid local repo map rejected: %v", err)
	}
	hosted := validLocalRepoMapData()
	hosted.Store = StoreNeo4j
	hosted.Hubs[0].Extractor = ExtractorSCIP
	if err := ValidateRepoMapData(hosted); err != nil {
		t.Fatalf("valid hosted repo map rejected: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*RepoMapData)
	}{
		{"bad store", func(d *RepoMapData) { d.Store = "sqlite3" }},
		{"negative count", func(d *RepoMapData) { d.FileCount = -1 }},
		{"nil hubs", func(d *RepoMapData) { d.Hubs = nil }},
		{"nil clusters", func(d *RepoMapData) { d.Clusters = nil }},
		{"zero byte_size", func(d *RepoMapData) { d.ByteSize = 0 }},
		{"over max byte_size", func(d *RepoMapData) { d.ByteSize = MaxRepoMapBytes + 1 }},
		{"negative estimated_tokens", func(d *RepoMapData) { d.EstimatedTokens = -1 }},
		{"bad token_estimate_method", func(d *RepoMapData) { d.TokenEstimateMethod = "tiktoken" }},
		{"bad hub start_line", func(d *RepoMapData) { d.Hubs[0].StartLine = 0 }},
		{"local scip hub extractor", func(d *RepoMapData) { d.Hubs[0].Extractor = ExtractorSCIP }},
		{"negative cluster count", func(d *RepoMapData) { d.Clusters[0].IncomingRefs = -1 }},
		{"nil cluster languages", func(d *RepoMapData) { d.Clusters[0].Languages = nil }},
		{"nil cluster top_symbols", func(d *RepoMapData) { d.Clusters[0].TopSymbols = nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d := validLocalRepoMapData()
			tc.mutate(&d)
			err := ValidateRepoMapData(d)
			if !errors.Is(err, ErrInvalidData) {
				t.Fatalf("ValidateRepoMapData() = %v, want wrapped ErrInvalidData", err)
			}
		})
	}
}
