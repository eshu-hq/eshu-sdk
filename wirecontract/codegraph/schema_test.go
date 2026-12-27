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
		{"get_repo_map", GetRepoMapSchemaJSON},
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

	repoMapSchema := mustParseSchema(t, "get_repo_map", GetRepoMapSchemaJSON())
	repoMapDefs := mustMap(t, repoMapSchema["$defs"], "get_repo_map.$defs")
	assertSchemaMeta(t, "get_repo_map", repoMapSchema)
	assertSchemaPropsMatchStruct(t, "get_repo_map#repo_map_hub", repoMapDefs["repo_map_hub"], reflect.TypeOf(RepoMapHub{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#module_cluster", repoMapDefs["module_cluster"], reflect.TypeOf(ModuleCluster{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#truth_omission", repoMapDefs["truth_omission"], reflect.TypeOf(wirecontract.TruthOmission{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#request", repoMapDefs["request"], reflect.TypeOf(RepoMapRequest{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#response_data", repoMapDefs["response_data"], reflect.TypeOf(RepoMapData{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#truth_envelope", repoMapDefs["truth_envelope"], reflect.TypeOf(wirecontract.TruthEnvelope{}))
	assertSchemaPropsMatchStruct(t, "get_repo_map#response", repoMapDefs["response"], reflect.TypeOf(wirecontract.ResponseEnvelope{}))
}

func TestEmbeddedSchemasModeConditionalInvariants(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		raw       []byte
		localCap  string
		hostedCap string
	}{
		{"detect_changes", DetectChangesSchemaJSON(), CapabilityLocalDetectChanges, CapabilityHostedDetectChanges},
		{"get_repo_map", GetRepoMapSchemaJSON(), CapabilityLocalGetRepoMap, CapabilityHostedGetRepoMap},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			schema := mustParseSchema(t, tc.name, tc.raw)
			defs := mustMap(t, schema["$defs"], tc.name+".$defs")

			// Verify data.store closed enum.
			dataDef := mustMap(t, defs["response_data"], tc.name+".response_data")
			dataProps := mustMap(t, dataDef["properties"], tc.name+".response_data.properties")
			storeDef := mustMap(t, dataProps["store"], tc.name+".response_data.store")
			assertStringEnum(t, tc.name+".store", storeDef["enum"], []string{StoreSQLite, StoreNeo4j})

			// Verify truth_envelope capability enum and if/then mode rules.
			truthDef := mustMap(t, defs["truth_envelope"], tc.name+".truth_envelope")
			truthProps := mustMap(t, truthDef["properties"], tc.name+".truth_envelope.properties")
			capDef := mustMap(t, truthProps["capability"], tc.name+".truth_envelope.capability")
			assertStringEnum(t, tc.name+".capability", capDef["enum"], []string{tc.localCap, tc.hostedCap})

			truthAllOf := mustSlice(t, truthDef["allOf"], tc.name+".truth_envelope.allOf")
			if len(truthAllOf) < 2 {
				t.Fatalf("%s truth_envelope.allOf has %d clauses, want >= 2 (local and hosted if/then)", tc.name, len(truthAllOf))
			}
			assertHasLocalAndHostedIfThen(t, tc.name+".truth_envelope", truthAllOf, tc.localCap, tc.hostedCap, false)

			// Verify response binds data.store to truth invariants via if/then.
			respDef := mustMap(t, defs["response"], tc.name+".response")
			respAllOf := mustSlice(t, respDef["allOf"], tc.name+".response.allOf")
			if len(respAllOf) < 2 {
				t.Fatalf("%s response.allOf has %d clauses, want >= 2 (sqlite and neo4j if/then)", tc.name, len(respAllOf))
			}
			assertHasLocalAndHostedIfThen(t, tc.name+".response", respAllOf, tc.localCap, tc.hostedCap, true)
		})
	}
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

	repoMapSchema := mustParseSchema(t, "get_repo_map", GetRepoMapSchemaJSON())
	repoMapDefs := mustMap(t, repoMapSchema["$defs"], "get_repo_map.$defs")
	rmData := RepoMapData{
		Store:               StoreNeo4j,
		FileCount:           1,
		NodeCount:           2,
		EdgeCount:           1,
		Hubs:                []RepoMapHub{},
		Clusters:            []ModuleCluster{},
		ByteSize:            128,
		EstimatedTokens:     32,
		TokenEstimateMethod: TokenEstimateMethodBytesDiv4,
	}
	assertPayloadConformsToDef(t, "get_repo_map#response_data", repoMapDefs["response_data"], rmData)

	// Fully populated structs exercise every omitempty key against the schema.
	next := 2
	fullDC := DetectChangesData{
		Store: StoreNeo4j, FileListTruth: FileListTruthExact, BaseRef: "main", Staged: true,
		Risk: RiskHigh, RiskReasons: []string{"r"}, Summary: DetectChangesSummary{ChangedFilesCount: 1},
		ChangedFiles:     []ChangedFile{{Path: "a.go", Status: FileStatusModified, Ranges: []LineRange{{Start: 1, End: 2}}}},
		ChangedSymbols:   []ChangedSymbolImpact{{Symbol: SymbolRecord{UID: "u", Path: "a.go", Name: "N", Qualified: "p.N", Kind: "function", Language: "go", Extractor: ExtractorSCIP, StartLine: 1, EndLine: 2, Signature: "func()", Receiver: "T", ModulePath: "p", ContentHash: "h", RepoID: "r"}, Callers: []TraversalHit{}, AffectedTests: []TraversalHit{}, TotalCallers: 1, CallersTruncated: true}},
		AffectedTests:    []SymbolRecord{},
		Count:            1,
		Total:            2,
		Limit:            1,
		Offset:           0,
		Truncated:        true,
		NextOffset:       &next,
		AffectedServices: []string{"svc"},
		CrossRepoCallers: []TraversalHit{},
	}
	assertPayloadConformsToDef(t, "detect_changes#response_data(full)", detectDefs["response_data"], fullDC)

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
	if reqRaw, ok := def["required"]; ok {
		for _, item := range mustSlice(t, reqRaw, label+".required") {
			reqKey := item.(string)
			if _, exists := props[reqKey]; !exists {
				t.Errorf("%s required key %q missing from properties", label, reqKey)
			}
			if _, ok := structFields[reqKey]; !ok {
				t.Errorf("%s required key %q missing from Go struct %s", label, reqKey, typ.Name())
			}
		}
		_ = requiredInStruct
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

func assertHasLocalAndHostedIfThen(t *testing.T, label string, clauses []any, localCap, hostedCap string, nestedTruth bool) {
	t.Helper()
	var sawLocal, sawHosted bool
	for _, rawClause := range clauses {
		clause := mustMap(t, rawClause, label+".allOf[]")
		thenObj := mustMap(t, clause["then"], label+".then")
		target := thenObj
		if nestedTruth {
			thenProps := mustMap(t, thenObj["properties"], label+".then.properties")
			target = mustMap(t, thenProps["truth"], label+".then.properties.truth")
		}
		props := mustMap(t, target["properties"], label+".then.truth.properties")
		capProp := mustMap(t, props["capability"], label+".then.truth.capability")
		switch capProp["const"] {
		case localCap:
			sawLocal = true
			notObj := mustMap(t, target["not"], label+".local.not")
			assertStringEnum(t, label+".local.not.required", notObj["required"], []string{"backend"})
			basisProp := mustMap(t, props["basis"], label+".local.basis")
			for _, item := range mustSlice(t, basisProp["enum"], label+".local.basis.enum") {
				if item == string(wirecontract.TruthBasisAuthoritativeGraph) {
					t.Errorf("%s local truth basis must not allow authoritative_graph", label)
				}
			}
			levelProp := mustMap(t, props["level"], label+".local.level")
			for _, item := range mustSlice(t, levelProp["enum"], label+".local.level.enum") {
				if item == string(wirecontract.TruthLevelExact) {
					t.Errorf("%s local truth level must not allow exact", label)
				}
			}
		case hostedCap:
			sawHosted = true
			profProp := mustMap(t, props["profile"], label+".hosted.profile")
			for _, item := range mustSlice(t, profProp["enum"], label+".hosted.profile.enum") {
				if item == string(wirecontract.ProfileLocalLightweight) {
					t.Errorf("%s hosted truth profile must not allow local_lightweight", label)
				}
			}
		}
	}
	if !sawLocal {
		t.Errorf("%s missing local if/then clause for %q", label, localCap)
	}
	if !sawHosted {
		t.Errorf("%s missing hosted if/then clause for %q", label, hostedCap)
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
