// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package codegraph

import (
	"reflect"
	"testing"

	"github.com/eshu-hq/eshu-sdk/wirecontract"
)

var (
	wantHostedProfiles = []string{
		string(wirecontract.ProfileLocalAuthoritative),
		string(wirecontract.ProfileLocalFullStack),
		string(wirecontract.ProfileProduction),
	}
	wantLocalLevels = []string{
		string(wirecontract.TruthLevelDerived),
		string(wirecontract.TruthLevelPartial),
		string(wirecontract.TruthLevelFallback),
	}
	wantLocalBases = []string{
		string(wirecontract.TruthBasisSemanticFacts),
		string(wirecontract.TruthBasisContentIndex),
		string(wirecontract.TruthBasisHybrid),
	}
	wantHostedBases = []string{
		string(wirecontract.TruthBasisAuthoritativeGraph),
		string(wirecontract.TruthBasisSemanticFacts),
		string(wirecontract.TruthBasisContentIndex),
		string(wirecontract.TruthBasisHybrid),
	}
	wantLocalExtractors = []string{
		ExtractorGoAST,
		ExtractorTreeSitter,
		ExtractorLexical,
	}
	wantAllExtractors = []string{
		ExtractorGoAST,
		ExtractorTreeSitter,
		ExtractorLexical,
		ExtractorSCIP,
	}
	wantLocalResolutions = []string{
		ResolutionSameFile,
		ResolutionImportBinding,
		ResolutionScopeUniqueName,
		ResolutionRepoUniqueName,
	}
	wantAllResolutions = []string{
		ResolutionSameFile,
		ResolutionImportBinding,
		ResolutionScopeUniqueName,
		ResolutionRepoUniqueName,
		ResolutionSCIP,
		ResolutionDeclared,
	}
)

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

			// Verify truth_envelope top-level closed enums and if/then mode rules.
			truthDef := mustMap(t, defs["truth_envelope"], tc.name+".truth_envelope")
			truthProps := mustMap(t, truthDef["properties"], tc.name+".truth_envelope.properties")
			assertStringEnum(t, tc.name+".level", mustMap(t, truthProps["level"], "level")["enum"], append([]string{string(wirecontract.TruthLevelExact)}, wantLocalLevels...))
			capDef := mustMap(t, truthProps["capability"], tc.name+".truth_envelope.capability")
			assertStringEnum(t, tc.name+".capability", capDef["enum"], []string{tc.localCap, tc.hostedCap})
			assertStringEnum(t, tc.name+".profile", mustMap(t, truthProps["profile"], "profile")["enum"], append([]string{string(wirecontract.ProfileLocalLightweight)}, wantHostedProfiles...))
			assertStringEnum(t, tc.name+".basis", mustMap(t, truthProps["basis"], "basis")["enum"], wantHostedBases)
			assertStringEnum(t, tc.name+".backend", mustMap(t, truthProps["backend"], "backend")["enum"], []string{string(wirecontract.GraphBackendNeo4j)})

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

func TestEmbeddedSchemasVocabBoundsAndPatterns(t *testing.T) {
	t.Parallel()

	t.Run("detect_changes", func(t *testing.T) {
		t.Parallel()
		schema := mustParseSchema(t, "detect_changes", DetectChangesSchemaJSON())
		defs := mustMap(t, schema["$defs"], "detect_changes.$defs")

		reqProps := mustMap(t, mustMap(t, defs["request"], "request")["properties"], "request.properties")
		assertIntBounds(t, "detect_changes.request.max_depth", mustMap(t, reqProps["max_depth"], "max_depth"), DefaultDetectChangesMaxDepth, 1, MaxDetectChangesDepth)
		assertIntBounds(t, "detect_changes.request.max_callers_per_symbol", mustMap(t, reqProps["max_callers_per_symbol"], "max_callers_per_symbol"), DefaultMaxCallersPerSymbol, 1, MaxCallersPerSymbol)
		assertIntBounds(t, "detect_changes.request.limit", mustMap(t, reqProps["limit"], "limit"), DefaultDetectChangesLimit, 1, MaxDetectChangesLimit)
		assertIntBounds(t, "detect_changes.request.offset", mustMap(t, reqProps["offset"], "offset"), 0, 0, MaxDetectChangesOffset)

		fieldsDef := mustMap(t, reqProps["fields"], "detect_changes.request.fields")
		assertNumberProp(t, "detect_changes.request.fields", fieldsDef, "maxItems", MaxFieldsCount)
		assertNonBlankStringSpec(t, "detect_changes.request.fields.items", mustMap(t, fieldsDef["items"], "fields.items"))

		cfProps := mustMap(t, mustMap(t, defs["changed_file"], "changed_file")["properties"], "changed_file.properties")
		assertNonBlankStringSpec(t, "detect_changes.changed_file.path", mustMap(t, cfProps["path"], "changed_file.path"))
		assertStringEnum(t, "detect_changes.changed_file.status", mustMap(t, cfProps["status"], "changed_file.status")["enum"], []string{
			FileStatusAdded, FileStatusModified, FileStatusDeleted, FileStatusRenamed, FileStatusUntracked,
		})

		symProps := mustMap(t, mustMap(t, defs["symbol_record"], "symbol_record")["properties"], "symbol_record.properties")
		assertStringEnum(t, "detect_changes.symbol_record.extractor", mustMap(t, symProps["extractor"], "extractor")["enum"], wantAllExtractors)

		hitProps := mustMap(t, mustMap(t, defs["traversal_hit"], "traversal_hit")["properties"], "traversal_hit.properties")
		assertStringEnum(t, "detect_changes.traversal_hit.resolution_method", mustMap(t, hitProps["resolution_method"], "resolution_method")["enum"], wantAllResolutions)

		dataProps := mustMap(t, mustMap(t, defs["response_data"], "response_data")["properties"], "response_data.properties")
		assertStringEnum(t, "detect_changes.response_data.risk", mustMap(t, dataProps["risk"], "risk")["enum"], []string{RiskLow, RiskMedium, RiskHigh})
		if got := mustMap(t, dataProps["file_list_truth"], "file_list_truth")["const"]; got != FileListTruthExact {
			t.Errorf("detect_changes.response_data.file_list_truth.const = %v, want %q", got, FileListTruthExact)
		}
	})

	t.Run("get_repo_map", func(t *testing.T) {
		t.Parallel()
		schema := mustParseSchema(t, "get_repo_map", GetRepoMapSchemaJSON())
		defs := mustMap(t, schema["$defs"], "get_repo_map.$defs")

		reqProps := mustMap(t, mustMap(t, defs["request"], "request")["properties"], "request.properties")
		assertIntBounds(t, "get_repo_map.request.max_hubs", mustMap(t, reqProps["max_hubs"], "max_hubs"), DefaultRepoMapMaxHubs, 1, MaxRepoMapHubs)
		assertIntBounds(t, "get_repo_map.request.max_clusters", mustMap(t, reqProps["max_clusters"], "max_clusters"), DefaultRepoMapMaxClusters, 1, MaxRepoMapClusters)
		assertIntBounds(t, "get_repo_map.request.max_bytes", mustMap(t, reqProps["max_bytes"], "max_bytes"), DefaultRepoMapMaxBytes, MinRepoMapMaxBytes, MaxRepoMapBytes)

		fieldsDef := mustMap(t, reqProps["fields"], "get_repo_map.request.fields")
		assertNumberProp(t, "get_repo_map.request.fields", fieldsDef, "maxItems", MaxFieldsCount)
		assertNonBlankStringSpec(t, "get_repo_map.request.fields.items", mustMap(t, fieldsDef["items"], "fields.items"))

		dataProps := mustMap(t, mustMap(t, defs["response_data"], "response_data")["properties"], "response_data.properties")
		byteSizeDef := mustMap(t, dataProps["byte_size"], "byte_size")
		assertNumberProp(t, "get_repo_map.response_data.byte_size", byteSizeDef, "minimum", 1)
		assertNumberProp(t, "get_repo_map.response_data.byte_size", byteSizeDef, "maximum", MaxRepoMapBytes)
		if got := mustMap(t, dataProps["token_estimate_method"], "token_estimate_method")["const"]; got != TokenEstimateMethodBytesDiv4 {
			t.Errorf("get_repo_map.response_data.token_estimate_method.const = %v, want %q", got, TokenEstimateMethodBytesDiv4)
		}

		hubProps := mustMap(t, mustMap(t, defs["repo_map_hub"], "repo_map_hub")["properties"], "repo_map_hub.properties")
		assertStringEnum(t, "get_repo_map.repo_map_hub.extractor", mustMap(t, hubProps["extractor"], "extractor")["enum"], wantAllExtractors)

		omissionProps := mustMap(t, mustMap(t, defs["truth_omission"], "truth_omission")["properties"], "truth_omission.properties")
		assertStringEnum(t, "get_repo_map.truth_omission.section", mustMap(t, omissionProps["section"], "section")["enum"], []string{"hubs", "clusters", "metadata"})
		if got := mustMap(t, omissionProps["detail"], "detail")["const"]; got != "response_byte_budget" {
			t.Errorf("get_repo_map.truth_omission.detail.const = %v, want %q", got, "response_byte_budget")
		}
	})
}

func TestEmbeddedSchemasLocalDataRestrictions(t *testing.T) {
	t.Parallel()

	t.Run("detect_changes", func(t *testing.T) {
		t.Parallel()
		schema := mustParseSchema(t, "detect_changes", DetectChangesSchemaJSON())
		defs := mustMap(t, schema["$defs"], "detect_changes.$defs")
		respAllOf := mustSlice(t, mustMap(t, defs["response"], "response")["allOf"], "response.allOf")
		localClause := mustMap(t, respAllOf[0], "response.allOf[0]")
		thenProps := mustMap(t, mustMap(t, localClause["then"], "local.then")["properties"], "local.then.properties")
		dataClause := mustMap(t, thenProps["data"], "local.then.properties.data")
		dataProps := mustMap(t, dataClause["properties"], "local.data.properties")

		csItemProps := mustMap(t, mustMap(t, mustMap(t, dataProps["changed_symbols"], "changed_symbols")["items"], "changed_symbols.items")["properties"], "changed_symbols.items.properties")
		csSymProps := mustMap(t, mustMap(t, csItemProps["symbol"], "changed_symbols.symbol")["properties"], "changed_symbols.symbol.properties")
		assertStringEnum(t, "local.changed_symbols.symbol.extractor", mustMap(t, csSymProps["extractor"], "extractor")["enum"], wantLocalExtractors)

		for _, hitField := range []string{"callers", "affected_tests"} {
			hitProps := mustMap(t, mustMap(t, mustMap(t, csItemProps[hitField], hitField)["items"], hitField+".items")["properties"], hitField+".items.properties")
			assertStringEnum(t, "local.changed_symbols."+hitField+".resolution_method", mustMap(t, hitProps["resolution_method"], "resolution_method")["enum"], wantLocalResolutions)
			hitSymProps := mustMap(t, mustMap(t, hitProps["symbol"], "symbol")["properties"], "symbol.properties")
			assertStringEnum(t, "local.changed_symbols."+hitField+".symbol.extractor", mustMap(t, hitSymProps["extractor"], "extractor")["enum"], wantLocalExtractors)
		}

		atItemProps := mustMap(t, mustMap(t, mustMap(t, dataProps["affected_tests"], "affected_tests")["items"], "affected_tests.items")["properties"], "affected_tests.items.properties")
		assertStringEnum(t, "local.affected_tests.extractor", mustMap(t, atItemProps["extractor"], "extractor")["enum"], wantLocalExtractors)

		notAnyOf := mustSlice(t, mustMap(t, dataClause["not"], "local.data.not")["anyOf"], "local.data.not.anyOf")
		if len(notAnyOf) != 2 {
			t.Fatalf("local.data.not.anyOf len = %d, want 2", len(notAnyOf))
		}
		assertStringEnum(t, "local.data.not.anyOf[0].required", mustMap(t, notAnyOf[0], "anyOf[0]")["required"], []string{"affected_services"})
		assertStringEnum(t, "local.data.not.anyOf[1].required", mustMap(t, notAnyOf[1], "anyOf[1]")["required"], []string{"cross_repo_callers"})
	})

	t.Run("get_repo_map", func(t *testing.T) {
		t.Parallel()
		schema := mustParseSchema(t, "get_repo_map", GetRepoMapSchemaJSON())
		defs := mustMap(t, schema["$defs"], "get_repo_map.$defs")
		respAllOf := mustSlice(t, mustMap(t, defs["response"], "response")["allOf"], "response.allOf")
		localClause := mustMap(t, respAllOf[0], "response.allOf[0]")
		thenProps := mustMap(t, mustMap(t, localClause["then"], "local.then")["properties"], "local.then.properties")
		dataProps := mustMap(t, mustMap(t, thenProps["data"], "local.then.properties.data")["properties"], "local.data.properties")

		hubProps := mustMap(t, mustMap(t, mustMap(t, dataProps["hubs"], "hubs")["items"], "hubs.items")["properties"], "hubs.items.properties")
		assertStringEnum(t, "local.hubs.extractor", mustMap(t, hubProps["extractor"], "extractor")["enum"], wantLocalExtractors)
	})
}

func assertFreshnessSchema(t *testing.T, label string, defs map[string]any) {
	t.Helper()
	truthProps := mustMap(t, mustMap(t, defs["truth_envelope"], label+".truth_envelope")["properties"], label+".truth_envelope.properties")
	freshnessDef := mustMap(t, truthProps["freshness"], label+".truth_envelope.freshness")
	assertSchemaPropsMatchStruct(t, label+"#truth_freshness", freshnessDef, reflect.TypeOf(wirecontract.TruthFreshness{}))

	fProps := mustMap(t, freshnessDef["properties"], label+".freshness.properties")
	assertStringEnum(t, label+".freshness.state", mustMap(t, fProps["state"], "freshness.state")["enum"], []string{
		string(wirecontract.FreshnessFresh),
		string(wirecontract.FreshnessStale),
		string(wirecontract.FreshnessBuilding),
		string(wirecontract.FreshnessUnavailable),
	})

	wantCauses := []string{
		string(wirecontract.FreshnessCausePendingRepoGeneration),
		string(wirecontract.FreshnessCauseReducerBacklog),
		string(wirecontract.FreshnessCauseDeadLetteredDomain),
		string(wirecontract.FreshnessCauseMissingCollectorCompletion),
		string(wirecontract.FreshnessCauseContentCoverageUnavailable),
		string(wirecontract.FreshnessCauseUnsupportedProfile),
		string(wirecontract.FreshnessCauseRetentionExpired),
		string(wirecontract.FreshnessCausePendingSearchVector),
	}
	causeEnum := mustMap(t, fProps["cause"], "freshness.cause")["enum"]
	assertStringEnum(t, label+".freshness.cause", causeEnum, wantCauses)
	for _, raw := range mustSlice(t, causeEnum, label+".freshness.cause.enum") {
		c := wirecontract.FreshnessCause(raw.(string))
		if !wirecontract.ValidFreshnessCause(c) {
			t.Errorf("%s freshness.cause %q rejected by wirecontract.ValidFreshnessCause", label, c)
		}
	}
}

func assertHasLocalAndHostedIfThen(t *testing.T, label string, clauses []any, localCap, hostedCap string, nestedTruth bool) {
	t.Helper()
	var sawLocal, sawHosted bool
	for _, rawClause := range clauses {
		clause := mustMap(t, rawClause, label+".allOf[]")
		ifObj := mustMap(t, clause["if"], label+".if")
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
			assertLocalIfAndThen(t, label+".local", ifObj, target, props, nestedTruth)
		case hostedCap:
			sawHosted = true
			assertHostedIfAndThen(t, label+".hosted", ifObj, props, nestedTruth)
		default:
			t.Errorf("%s unexpected capability const %v in allOf clause", label, capProp["const"])
		}
	}
	if !sawLocal {
		t.Errorf("%s missing local if/then clause for %q", label, localCap)
	}
	if !sawHosted {
		t.Errorf("%s missing hosted if/then clause for %q", label, hostedCap)
	}
}

func assertLocalIfAndThen(t *testing.T, label string, ifObj, target, props map[string]any, nestedTruth bool) {
	t.Helper()
	ifProps := mustMap(t, ifObj["properties"], label+".if.properties")
	if nestedTruth {
		assertStringEnum(t, label+".if.required", ifObj["required"], []string{"data"})
		dataIf := mustMap(t, ifProps["data"], label+".if.properties.data")
		assertStringEnum(t, label+".if.data.required", dataIf["required"], []string{"store"})
		storeIf := mustMap(t, mustMap(t, dataIf["properties"], label+".if.data.properties")["store"], label+".if.data.store")
		if got := storeIf["const"]; got != StoreSQLite {
			t.Errorf("%s.if.data.store.const = %v, want %q", label, got, StoreSQLite)
		}
		profProp := mustMap(t, props["profile"], label+".then.truth.profile")
		if got := profProp["const"]; got != string(wirecontract.ProfileLocalLightweight) {
			t.Errorf("%s.then.truth.profile.const = %v, want %q", label, got, wirecontract.ProfileLocalLightweight)
		}
	} else {
		assertStringEnum(t, label+".if.required", ifObj["required"], []string{"profile"})
		profIf := mustMap(t, ifProps["profile"], label+".if.properties.profile")
		if got := profIf["const"]; got != string(wirecontract.ProfileLocalLightweight) {
			t.Errorf("%s.if.profile.const = %v, want %q", label, got, wirecontract.ProfileLocalLightweight)
		}
	}

	assertStringEnum(t, label+".then.level.enum", mustMap(t, props["level"], label+".level")["enum"], wantLocalLevels)
	assertStringEnum(t, label+".then.basis.enum", mustMap(t, props["basis"], label+".basis")["enum"], wantLocalBases)
	notObj := mustMap(t, target["not"], label+".not")
	assertStringEnum(t, label+".not.required", notObj["required"], []string{"backend"})
}

func assertHostedIfAndThen(t *testing.T, label string, ifObj, props map[string]any, nestedTruth bool) {
	t.Helper()
	ifProps := mustMap(t, ifObj["properties"], label+".if.properties")
	if nestedTruth {
		assertStringEnum(t, label+".if.required", ifObj["required"], []string{"data"})
		dataIf := mustMap(t, ifProps["data"], label+".if.properties.data")
		assertStringEnum(t, label+".if.data.required", dataIf["required"], []string{"store"})
		storeIf := mustMap(t, mustMap(t, dataIf["properties"], label+".if.data.properties")["store"], label+".if.data.store")
		if got := storeIf["const"]; got != StoreNeo4j {
			t.Errorf("%s.if.data.store.const = %v, want %q", label, got, StoreNeo4j)
		}
	} else {
		assertStringEnum(t, label+".if.required", ifObj["required"], []string{"profile"})
		profIf := mustMap(t, ifProps["profile"], label+".if.properties.profile")
		assertStringEnum(t, label+".if.profile.enum", profIf["enum"], wantHostedProfiles)
	}

	assertStringEnum(t, label+".then.profile.enum", mustMap(t, props["profile"], label+".profile")["enum"], wantHostedProfiles)
	assertStringEnum(t, label+".then.basis.enum", mustMap(t, props["basis"], label+".basis")["enum"], wantHostedBases)
	backendProp := mustMap(t, props["backend"], label+".backend")
	if got := backendProp["const"]; got != string(wirecontract.GraphBackendNeo4j) {
		t.Errorf("%s.then.backend.const = %v, want %q", label, got, wirecontract.GraphBackendNeo4j)
	}
}

func assertIntBounds(t *testing.T, label string, obj map[string]any, defVal, minVal, maxVal int) {
	t.Helper()
	assertNumberProp(t, label, obj, "default", defVal)
	assertNumberProp(t, label, obj, "minimum", minVal)
	assertNumberProp(t, label, obj, "maximum", maxVal)
}

func assertNonBlankStringSpec(t *testing.T, label string, obj map[string]any) {
	t.Helper()
	if got := obj["type"]; got != "string" {
		t.Errorf("%s.type = %v, want %q", label, got, "string")
	}
	assertNumberProp(t, label, obj, "minLength", 1)
	if got := obj["pattern"]; got != `\S` {
		t.Errorf("%s.pattern = %v, want %q", label, got, `\S`)
	}
}
