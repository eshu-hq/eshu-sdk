// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package codegraph

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func TestResolutionMethodHelpers(t *testing.T) {
	t.Parallel()

	localMethods := []string{
		ResolutionSameFile,
		ResolutionImportBinding,
		ResolutionScopeUniqueName,
		ResolutionRepoUniqueName,
	}
	for _, m := range localMethods {
		if !IsLocalResolutionMethod(m) {
			t.Errorf("IsLocalResolutionMethod(%q) = false, want true", m)
		}
		if !IsValidResolutionMethod(m) {
			t.Errorf("IsValidResolutionMethod(%q) = false, want true", m)
		}
	}

	hostedOnly := []string{ResolutionSCIP, ResolutionDeclared}
	for _, m := range hostedOnly {
		if IsLocalResolutionMethod(m) {
			t.Errorf("IsLocalResolutionMethod(%q) = true, want false", m)
		}
		if !IsValidResolutionMethod(m) {
			t.Errorf("IsValidResolutionMethod(%q) = false, want true", m)
		}
	}

	invalid := []string{"", "unspecified", "heuristic", " same_file "}
	for _, m := range invalid {
		if IsLocalResolutionMethod(m) {
			t.Errorf("IsLocalResolutionMethod(%q) = true, want false", m)
		}
		if IsValidResolutionMethod(m) {
			t.Errorf("IsValidResolutionMethod(%q) = true, want false", m)
		}
	}
}

func TestLocalDetectChangesSerializesWithoutExtraneousKeys(t *testing.T) {
	t.Parallel()

	next := 10
	local := DetectChangesData{
		Store:         StoreSQLite,
		FileListTruth: FileListTruthExact,
		BaseRef:       "HEAD~1",
		Staged:        false,
		Risk:          RiskMedium,
		RiskReasons:   []string{"exported symbol modified"},
		Summary: DetectChangesSummary{
			ChangedFilesCount:   1,
			ChangedSymbolsCount: 1,
			DirectCallersCount:  1,
			TotalCallersCount:   1,
			AffectedTestsCount:  1,
			ExportedTouched:     1,
			CrossModuleCallers:  0,
		},
		ChangedFiles: []ChangedFile{
			{Path: "pkg/a.go", Status: FileStatusModified, Ranges: []LineRange{{Start: 10, End: 15}}},
		},
		ChangedSymbols: []ChangedSymbolImpact{
			{
				Symbol: SymbolRecord{
					UID: "sym:a", Path: "pkg/a.go", Name: "Alpha", Qualified: "pkg.Alpha",
					Kind: "function", Language: "go", Extractor: ExtractorGoAST,
					Exported: true, IsTest: false, StartLine: 10, EndLine: 20,
				},
				Callers: []TraversalHit{
					{
						Symbol: SymbolRecord{
							UID: "sym:b", Path: "pkg/b.go", Name: "Beta", Qualified: "pkg.Beta",
							Kind: "function", Language: "go", Extractor: ExtractorGoAST,
							StartLine: 5, EndLine: 12,
						},
						Depth:            1,
						ResolutionMethod: ResolutionSameFile,
						CallLine:         8,
					},
				},
				AffectedTests:    []TraversalHit{},
				TotalCallers:     1,
				CallersTruncated: false,
			},
		},
		AffectedTests: []SymbolRecord{
			{
				UID: "sym:test", Path: "pkg/a_test.go", Name: "TestAlpha", Qualified: "pkg.TestAlpha",
				Kind: "function", Language: "go", Extractor: ExtractorGoAST,
				IsTest: true, StartLine: 1, EndLine: 9,
			},
		},
		Count:      1,
		Total:      11,
		Limit:      10,
		Offset:     0,
		Truncated:  true,
		NextOffset: &next,
	}

	raw, err := json.Marshal(local)
	if err != nil {
		t.Fatalf("marshal local DetectChangesData: %v", err)
	}

	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatalf("unmarshal wire map: %v", err)
	}
	for _, hostedKey := range []string{"affected_services", "cross_repo_callers"} {
		if _, exists := wire[hostedKey]; exists {
			t.Errorf("local DetectChangesData emitted hosted-only key %q", hostedKey)
		}
	}
	symbols := wire["changed_symbols"].([]any)
	firstSym := symbols[0].(map[string]any)["symbol"].(map[string]any)
	if _, exists := firstSym["repo_id"]; exists {
		t.Errorf("local SymbolRecord emitted hosted-only key repo_id")
	}

	var roundTrip DetectChangesData
	if err := json.Unmarshal(raw, &roundTrip); err != nil {
		t.Fatalf("unmarshal round-trip: %v", err)
	}
	if !reflect.DeepEqual(roundTrip, local) {
		t.Fatalf("round-trip mismatch:\n got: %+v\nwant: %+v", roundTrip, local)
	}
}

func TestHostedDetectChangesRoundTripWithOptionalFields(t *testing.T) {
	t.Parallel()

	hosted := DetectChangesData{
		Store:            StoreNeo4j,
		FileListTruth:    FileListTruthExact,
		Staged:           false,
		Risk:             RiskHigh,
		RiskReasons:      []string{"cross-repo callers affected"},
		Summary:          DetectChangesSummary{ChangedFilesCount: 1, ChangedSymbolsCount: 1, CrossModuleCallers: 2},
		ChangedFiles:     []ChangedFile{{Path: "api/handler.go", Status: FileStatusModified, Ranges: []LineRange{{Start: 1, End: 5}}}},
		ChangedSymbols:   []ChangedSymbolImpact{},
		AffectedTests:    []SymbolRecord{},
		Count:            0,
		Total:            0,
		Limit:            DefaultDetectChangesLimit,
		Offset:           0,
		Truncated:        false,
		AffectedServices: []string{"billing-api", "checkout-worker"},
		CrossRepoCallers: []TraversalHit{
			{
				Symbol: SymbolRecord{
					UID: "sym:ext", Path: "cmd/main.go", Name: "Call", Qualified: "ext.Call",
					Kind: "function", Language: "go", Extractor: ExtractorSCIP,
					StartLine: 40, EndLine: 55, RepoID: "eshu-hq/checkout",
				},
				Depth:            2,
				ResolutionMethod: ResolutionSCIP,
				CallLine:         44,
			},
		},
	}

	raw, err := json.Marshal(hosted)
	if err != nil {
		t.Fatalf("marshal hosted DetectChangesData: %v", err)
	}
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatalf("unmarshal hosted wire map: %v", err)
	}
	for _, key := range []string{"affected_services", "cross_repo_callers"} {
		if _, exists := wire[key]; !exists {
			t.Errorf("hosted DetectChangesData missing expected key %q", key)
		}
	}
	var roundTrip DetectChangesData
	if err := json.Unmarshal(raw, &roundTrip); err != nil {
		t.Fatalf("unmarshal hosted round-trip: %v", err)
	}
	if !reflect.DeepEqual(roundTrip, hosted) {
		t.Fatalf("hosted round-trip mismatch:\n got: %+v\nwant: %+v", roundTrip, hosted)
	}
}

func TestRepoMapDataRoundTrip(t *testing.T) {
	t.Parallel()

	rm := RepoMapData{
		Store:        StoreSQLite,
		WorktreeRoot: "/repo",
		FileCount:    12,
		NodeCount:    120,
		EdgeCount:    240,
		Languages:    []string{"go"},
		Hubs: []RepoMapHub{
			{
				UID: "sym:hub", Name: "Serve", Qualified: "api.Serve", Kind: "function",
				Path: "api/server.go", StartLine: 15, InDegree: 18, OutDegree: 4,
				Language: "go", Extractor: ExtractorGoAST,
			},
		},
		Clusters: []ModuleCluster{
			{
				ModulePath: "api", FileCount: 5, SymbolCount: 50,
				Languages: []string{"go"}, TopSymbols: []string{"Serve"},
				ImportsOut: []string{"store"}, IncomingRefs: 9,
			},
		},
		ByteSize:            1024,
		EstimatedTokens:     256,
		TokenEstimateMethod: TokenEstimateMethodBytesDiv4,
	}

	raw, err := json.Marshal(rm)
	if err != nil {
		t.Fatalf("marshal RepoMapData: %v", err)
	}
	var roundTrip RepoMapData
	if err := json.Unmarshal(raw, &roundTrip); err != nil {
		t.Fatalf("unmarshal RepoMapData: %v", err)
	}
	if !reflect.DeepEqual(roundTrip, rm) {
		t.Fatalf("RepoMapData round-trip mismatch:\n got: %+v\nwant: %+v", roundTrip, rm)
	}
}

func TestLocalRequestsSerializeWithoutExtraneousKeys(t *testing.T) {
	t.Parallel()

	dcReq := DetectChangesRequest{
		BaseRef:             "HEAD~1",
		Staged:              true,
		IncludeUntracked:    true,
		MaxDepth:            DefaultDetectChangesMaxDepth,
		MaxCallersPerSymbol: DefaultMaxCallersPerSymbol,
		Limit:               DefaultDetectChangesLimit,
		Offset:              5,
		Fields:              []string{"risk", "summary"},
		RepoID:              "worktree-1",
	}
	raw, err := json.Marshal(dcReq)
	if err != nil {
		t.Fatalf("marshal local DetectChangesRequest: %v", err)
	}
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatalf("unmarshal local DetectChangesRequest: %v", err)
	}
	for _, hostedKey := range []string{"changed_files", "commit_range"} {
		if _, exists := wire[hostedKey]; exists {
			t.Errorf("local DetectChangesRequest emitted hosted-only key %q", hostedKey)
		}
	}
	var dcRoundTrip DetectChangesRequest
	if err := json.Unmarshal(raw, &dcRoundTrip); err != nil {
		t.Fatalf("unmarshal DetectChangesRequest round-trip: %v", err)
	}
	if !reflect.DeepEqual(dcRoundTrip, dcReq) {
		t.Fatalf("DetectChangesRequest round-trip mismatch:\n got: %+v\nwant: %+v", dcRoundTrip, dcReq)
	}

	rmReq := RepoMapRequest{
		MaxHubs:     DefaultRepoMapMaxHubs,
		MaxClusters: DefaultRepoMapMaxClusters,
		MaxBytes:    DefaultRepoMapMaxBytes,
		Fields:      []string{"hubs"},
		RepoID:      "worktree-1",
	}
	rmRaw, err := json.Marshal(rmReq)
	if err != nil {
		t.Fatalf("marshal RepoMapRequest: %v", err)
	}
	var rmRoundTrip RepoMapRequest
	if err := json.Unmarshal(rmRaw, &rmRoundTrip); err != nil {
		t.Fatalf("unmarshal RepoMapRequest round-trip: %v", err)
	}
	if !reflect.DeepEqual(rmRoundTrip, rmReq) {
		t.Fatalf("RepoMapRequest round-trip mismatch:\n got: %+v\nwant: %+v", rmRoundTrip, rmReq)
	}
}

func TestCodegraphImportsOnlyStdlibAndParentWirecontract(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("glob *.go = %v, %v", files, err)
	}
	var nonTest []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		nonTest = append(nonTest, file)
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}
		for _, spec := range parsed.Imports {
			imp := strings.Trim(spec.Path.Value, `"`)
			if imp == "github.com/eshu-hq/eshu-sdk/wirecontract" {
				continue
			}
			if first, _, _ := strings.Cut(imp, "/"); strings.Contains(first, ".") {
				t.Errorf("%s imports disallowed non-stdlib package %q", file, imp)
			}
		}
	}
	sort.Strings(nonTest)
	if len(nonTest) == 0 {
		t.Fatal("expected at least one non-test .go source file in codegraph")
	}
}
