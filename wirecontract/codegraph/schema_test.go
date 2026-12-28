// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package codegraph

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/wirecontract"
)

func TestEmbeddedSchemasReturnDefensiveCopies(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		fn   func() []byte
	}{
		{"detect_changes", DetectChangesSchemaJSON},
		{"get_repo_map", RepoMapSchemaJSON},
		//nolint:staticcheck // SA1019: intentionally exercising the deprecated alias.
		{"get_repo_map_deprecated_alias", GetRepoMapSchemaJSON},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			first := tc.fn()
			if len(first) == 0 {
				t.Fatalf("%s schema returned empty slice", tc.name)
			}
			orig := append([]byte(nil), first...)
			first[0] = 'X'

			second := tc.fn()
			if !bytes.Equal(second, orig) {
				t.Fatalf("%s schema mutation leaked across calls", tc.name)
			}
		})
	}
}

func TestEmbeddedSchemasLockstepWithStructs(t *testing.T) {
	t.Parallel()

	detectSchema := mustParseSchema(t, "detect_changes", DetectChangesSchemaJSON())
	detectDefs := mustMap(t, detectSchema["$defs"], "detect_changes.$defs")
	assertSchemaMeta(t, "detect_changes", detectSchema)
	assertSchemaPropsMatchStruct(t, "detect_changes#line_range", detectDefs["line_range"], reflect.TypeOf(LineRange{}))
	assertSchemaPropsMatchStruct(t, "detect_changes#changed_file", detectDefs["changed_file"], reflect.TypeOf(ChangedFile{}))
	assertSchemaPropsMatchStruct(t, "detect_changes#symbol_record", detectDefs["symbol_record"], reflect.TypeOf(SymbolRecord{}))
	assertSchemaPropsMatchStruct(t, "detect_changes#traversal_hit", detectDefs["traversal_hit"], reflect.TypeOf(TraversalHit{}))
	assertSchemaPropsMatchStruct(t, "detect_changes#changed_symbol_impact", detectDefs["changed_symbol_impact"], reflect.TypeOf(ChangedSymbolImpact{}))
	assertSchemaPropsMatchStruct(t, "detect_changes#summary", detectDefs["summary"], reflect.TypeOf(DetectChangesSummary{}))
	assertSchemaPropsMatchStruct(t, "detect_changes#request", detectDefs["request"], reflect.TypeOf(DetectChangesRequest{}))
	assertSchemaPropsMatchStruct(t, "detect_changes#response_data", detectDefs["response_data"], reflect.TypeOf(DetectChangesData{}))
	assertSchemaPropsMatchStruct(t, "detect_changes#truth_envelope", detectDefs["truth_envelope"], reflect.TypeOf(wirecontract.TruthEnvelope{}))
	assertSchemaPropsMatchStruct(t, "detect_changes#response", detectDefs["response"], reflect.TypeOf(wirecontract.ResponseEnvelope{}))
	assertFreshnessSchema(t, "detect_changes", detectDefs)

	repoMapSchema := mustParseSchema(t, "get_repo_map", RepoMapSchemaJSON())
	repoMapDefs := mustMap(t, repoMapSchema["$defs"], "get_repo_map.$defs")
	assertSchemaMeta(t, "get_repo_map", repoMapSchema)
	assertSchemaPropsMatchStruct(t, "get_repo_map#repo_map_hub", repoMapDefs["repo_map_hub"], reflect.TypeOf(RepoMapHub{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#module_cluster", repoMapDefs["module_cluster"], reflect.TypeOf(ModuleCluster{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#truth_omission", repoMapDefs["truth_omission"], reflect.TypeOf(wirecontract.TruthOmission{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#request", repoMapDefs["request"], reflect.TypeOf(RepoMapRequest{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#response_data", repoMapDefs["response_data"], reflect.TypeOf(RepoMapData{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#truth_envelope", repoMapDefs["truth_envelope"], reflect.TypeOf(wirecontract.TruthEnvelope{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#response", repoMapDefs["response"], reflect.TypeOf(wirecontract.ResponseEnvelope{}))
	assertFreshnessSchema(t, "get_repo_map", repoMapDefs)
}

func TestPopulatedPayloadsMatchSchemaRequiredKeys(t *testing.T) {
	t.Parallel()

	detectSchema := mustParseSchema(t, "detect_changes", DetectChangesSchemaJSON())
	detectDefs := mustMap(t, detectSchema["$defs"], "detect_changes.$defs")
	dcData := DetectChangesData{
		Store:          StoreSQLite,
		FileListTruth:  FileListTruthExact,
		Staged:         false,
		Risk:           RiskLow,
		RiskReasons:    []string{},
		Summary:        DetectChangesSummary{},
		ChangedFiles:   []ChangedFile{},
		ChangedSymbols: []ChangedSymbolImpact{},
		AffectedTests:  []SymbolRecord{},
		Count:          0,
		Total:          0,
		Limit:          DefaultDetectChangesLimit,
		Offset:         0,
		Truncated:      false,
	}
	assertPayloadConformsToDef(t, "detect_changes#response_data", detectDefs["response_data"], dcData)

	repoMapSchema := mustParseSchema(t, "get_repo_map", RepoMapSchemaJSON())
	repoMapDefs := mustMap(t, repoMapSchema["$defs"], "get_repo_map.$defs")
	hub := RepoMapHub{
		UID:       "sym:hub",
		Name:      "Serve",
		Qualified: "api.Serve",
		Kind:      "function",
		Path:      "api/server.go",
		StartLine: 15,
		InDegree:  18,
		OutDegree: 4,
		Language:  "go",
		Extractor: ExtractorGoAST,
	}
	cluster := ModuleCluster{
		ModulePath:   "api",
		FileCount:    5,
		SymbolCount:  50,
		Languages:    []string{"go"},
		TopSymbols:   []string{"Serve"},
		ImportsOut:   []string{"store"},
		IncomingRefs: 9,
	}
	rmData := RepoMapData{
		Store:               StoreNeo4j,
		WorktreeRoot:        "/workspace/repo",
		FileCount:           5,
		NodeCount:           50,
		EdgeCount:           80,
		Languages:           []string{"go"},
		Hubs:                []RepoMapHub{hub},
		Clusters:            []ModuleCluster{cluster},
		ByteSize:            512,
		EstimatedTokens:     128,
		TokenEstimateMethod: TokenEstimateMethodBytesDiv4,
	}
	assertPayloadConformsToDef(t, "get_repo_map#response_data", repoMapDefs["response_data"], rmData)
	assertPayloadConformsToDef(t, "get_repo_map#repo_map_hub", repoMapDefs["repo_map_hub"], hub)
	assertPayloadConformsToDef(t, "get_repo_map#module_cluster", repoMapDefs["module_cluster"], cluster)

	// Fully populated structs exercise every omitempty key and nested item def.
	next := 2
	callerHit := TraversalHit{
		Symbol: SymbolRecord{
			UID: "sym:caller", Path: "b.go", Name: "Caller", Qualified: "p.Caller",
			Kind: "function", Language: "go", Extractor: ExtractorGoAST,
			Exported: true, StartLine: 10, EndLine: 20, RepoID: "r",
		},
		Depth:            1,
		ResolutionMethod: ResolutionImportBinding,
		CallLine:         14,
	}
	testSym := SymbolRecord{
		UID: "sym:test", Path: "a_test.go", Name: "TestN", Qualified: "p.TestN",
		Kind: "function", Language: "go", Extractor: ExtractorGoAST,
		IsTest: true, StartLine: 1, EndLine: 12, RepoID: "r",
	}
	testHit := TraversalHit{
		Symbol:           testSym,
		Depth:            1,
		ResolutionMethod: ResolutionSameFile,
		CallLine:         5,
	}
	crossRepoHit := TraversalHit{
		Symbol: SymbolRecord{
			UID: "sym:ext", Path: "cmd/main.go", Name: "ExtCall", Qualified: "ext.ExtCall",
			Kind: "function", Language: "go", Extractor: ExtractorSCIP,
			StartLine: 30, EndLine: 45, RepoID: "eshu-hq/ext",
		},
		Depth:            2,
		ResolutionMethod: ResolutionSCIP,
		CallLine:         36,
	}
	impact := ChangedSymbolImpact{
		Symbol: SymbolRecord{
			UID: "u", Path: "a.go", Name: "N", Qualified: "p.N",
			Kind: "function", Language: "go", Extractor: ExtractorSCIP,
			StartLine: 1, EndLine: 2, Signature: "func()", Receiver: "T",
			ModulePath: "p", ContentHash: "h", RepoID: "r",
		},
		Callers:          []TraversalHit{callerHit},
		AffectedTests:    []TraversalHit{testHit},
		TotalCallers:     2,
		CallersTruncated: true,
	}
	fullDC := DetectChangesData{
		Store:            StoreNeo4j,
		FileListTruth:    FileListTruthExact,
		BaseRef:          "main",
		Staged:           true,
		Risk:             RiskHigh,
		RiskReasons:      []string{"r"},
		Summary:          DetectChangesSummary{ChangedFilesCount: 1, ChangedSymbolsCount: 1, DirectCallersCount: 1, TotalCallersCount: 2, AffectedTestsCount: 1},
		ChangedFiles:     []ChangedFile{{Path: "a.go", Status: FileStatusModified, Ranges: []LineRange{{Start: 1, End: 2}}}},
		ChangedSymbols:   []ChangedSymbolImpact{impact},
		AffectedTests:    []SymbolRecord{testSym},
		Count:            1,
		Total:            2,
		Limit:            1,
		Offset:           0,
		Truncated:        true,
		NextOffset:       &next,
		AffectedServices: []string{"svc"},
		CrossRepoCallers: []TraversalHit{crossRepoHit},
	}
	assertPayloadConformsToDef(t, "detect_changes#response_data(full)", detectDefs["response_data"], fullDC)
	assertPayloadConformsToDef(t, "detect_changes#changed_symbol_impact(full)", detectDefs["changed_symbol_impact"], impact)
	assertPayloadConformsToDef(t, "detect_changes#traversal_hit(caller)", detectDefs["traversal_hit"], callerHit)
	assertPayloadConformsToDef(t, "detect_changes#traversal_hit(cross_repo)", detectDefs["traversal_hit"], crossRepoHit)
	assertPayloadConformsToDef(t, "detect_changes#symbol_record(test)", detectDefs["symbol_record"], testSym)

	fullDCReq := DetectChangesRequest{
		BaseRef: "main", Staged: true, IncludeUntracked: true,
		MaxDepth: 2, MaxCallersPerSymbol: 5, Limit: 10, Offset: 1,
		Fields: []string{"risk"}, RepoID: "r",
		ChangedFiles: []ChangedFile{{Path: "a.go", Status: FileStatusAdded, Ranges: []LineRange{{Start: 1, End: 1}}}},
		CommitRange:  "a..b",
	}
	assertPayloadConformsToDef(t, "detect_changes#request(full)", detectDefs["request"], fullDCReq)

	fullRMReq := RepoMapRequest{MaxHubs: 5, MaxClusters: 5, MaxBytes: 1024, Fields: []string{"hubs"}, RepoID: "r"}
	assertPayloadConformsToDef(t, "get_repo_map#request(full)", repoMapDefs["request"], fullRMReq)
}

func mustParseSchema(t *testing.T, label string, raw []byte) map[string]any {
	t.Helper()
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("unmarshal %s schema: %v", label, err)
	}
	return schema
}

func assertSchemaMeta(t *testing.T, label string, schema map[string]any) {
	t.Helper()
	if got := schema["$schema"]; got != "https://json-schema.org/draft/2020-12/schema" {
		t.Errorf("%s $schema = %v, want Draft 2020-12", label, got)
	}
	if id, _ := schema["$id"].(string); id == "" {
		t.Errorf("%s missing $id", label)
	}
	if title, _ := schema["title"].(string); title == "" {
		t.Errorf("%s missing title", label)
	}
}

func assertSchemaPropsMatchStruct(t *testing.T, label string, rawDef any, typ reflect.Type) {
	t.Helper()
	def := mustMap(t, rawDef, label)
	props := mustMap(t, def["properties"], label+".properties")

	structFields := make(map[string]struct{}, typ.NumField())
	requiredInStruct := make(map[string]struct{}, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		tag := typ.Field(i).Tag.Get("json")
		parts := strings.Split(tag, ",")
		name := parts[0]
		if name == "" || name == "-" {
			continue
		}
		structFields[name] = struct{}{}
		hasOmitEmpty := false
		for _, opt := range parts[1:] {
			if opt == "omitempty" {
				hasOmitEmpty = true
			}
		}
		if !hasOmitEmpty {
			requiredInStruct[name] = struct{}{}
		}
		if _, exists := props[name]; !exists {
			t.Errorf("%s schema missing Go struct field %q", label, name)
		}
	}
	for prop := range props {
		if _, exists := structFields[prop]; !exists {
			t.Errorf("%s schema declares unknown property %q not in Go struct %s", label, prop, typ.Name())
		}
	}

	reqSet := make(map[string]struct{})
	if reqRaw, ok := def["required"]; ok {
		for _, item := range mustSlice(t, reqRaw, label+".required") {
			reqKey := item.(string)
			if _, exists := props[reqKey]; !exists {
				t.Errorf("%s required key %q missing from properties", label, reqKey)
			}
			if _, ok := structFields[reqKey]; !ok {
				t.Errorf("%s required key %q missing from Go struct %s", label, reqKey, typ.Name())
			}
			reqSet[reqKey] = struct{}{}
		}
	}
	for name := range requiredInStruct {
		if _, ok := reqSet[name]; !ok {
			t.Errorf("%s schema required missing non-omitempty Go struct field %q", label, name)
		}
	}
}

func assertPayloadConformsToDef(t *testing.T, label string, rawDef any, payload any) {
	t.Helper()
	def := mustMap(t, rawDef, label)
	props := mustMap(t, def["properties"], label+".properties")

	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("%s marshal: %v", label, err)
	}
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatalf("%s unmarshal: %v", label, err)
	}
	if reqRaw, ok := def["required"]; ok {
		for _, item := range mustSlice(t, reqRaw, label+".required") {
			key := item.(string)
			if _, exists := wire[key]; !exists {
				t.Errorf("%s payload missing required key %q", label, key)
			}
		}
	}
	for key := range wire {
		if _, allowed := props[key]; !allowed {
			t.Errorf("%s payload emitted undocumented key %q", label, key)
		}
	}
}

func assertStringEnum(t *testing.T, label string, raw any, want []string) {
	t.Helper()
	items := mustSlice(t, raw, label)
	got := make([]string, 0, len(items))
	for _, item := range items {
		s, ok := item.(string)
		if !ok {
			t.Fatalf("%s enum element %v is not a string", label, item)
		}
		got = append(got, s)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %v, want %v", label, got, want)
	}
}

func assertNumberProp(t *testing.T, label string, obj map[string]any, key string, want int) {
	t.Helper()
	raw, ok := obj[key]
	if !ok {
		t.Errorf("%s missing %q (want %d)", label, key, want)
		return
	}
	f, ok := raw.(float64)
	if !ok || int(f) != want || float64(int(f)) != f {
		t.Errorf("%s.%s = %v (%T), want %d", label, key, raw, raw, want)
	}
}

func mustMap(t *testing.T, v any, label string) map[string]any {
	t.Helper()
	m, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("%s is %T, want map[string]any", label, v)
	}
	return m
}

func mustSlice(t *testing.T, v any, label string) []any {
	t.Helper()
	s, ok := v.([]any)
	if !ok {
		t.Fatalf("%s is %T, want []any", label, v)
	}
	return s
}
