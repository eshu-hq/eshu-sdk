// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package docfacts

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/eshu-hq/eshu-sdk/factschema/identity"
)

func strPtr(value string) *string { return &value }
func boolPtrOf(value bool) *bool  { return &value }

// The hex literals below are the golden vectors both import collectors
// pin against core facts.StableID, hardcoded so any drift in encoding,
// key order, or identity fields fails here first.
func TestStableIDKnownVectors(t *testing.T) {
	t.Parallel()

	const wantDocument = "2bce7c3c81d83463003f0c078f3c6d7ca394a689a03979b2c0d710489c70c6b2"
	got := DocumentStableID(DocumentPayload{
		SourceID: "s", DocumentID: "d", ExternalID: "e", RevisionID: "r",
	})
	if got != wantDocument {
		t.Fatalf("DocumentStableID = %q, want %q", got, wantDocument)
	}
	if again := DocumentStableID(DocumentPayload{
		SourceID: "s", DocumentID: "d", ExternalID: "e", RevisionID: "r",
	}); got != again {
		t.Fatalf("stable ID not deterministic: %q vs %q", got, again)
	}

	const wantSection = "04b20d14894a15085de0008447a5ff02a9801b7834ba4c2ccd29ec69ac3d6eea"
	gotSection := SectionStableID(SectionPayload{
		DocumentID: "doc:1", RevisionID: "r", SectionID: "transcript:1",
		OrdinalPath: []int{1},
	})
	if gotSection != wantSection {
		t.Fatalf("SectionStableID = %q, want %q", gotSection, wantSection)
	}

	const wantFactID = "1747e3f2f20ad9fbce52915428eaff3c66eeb7416205bd5238ca415f8bd050ba"
	gotFactID := StableID("DocumentationMediaFact", map[string]any{
		"fact_kind":     DocumentFactKind,
		"stable_key":    wantDocument,
		"scope_id":      "sc",
		"generation_id": "g",
	})
	if gotFactID != wantFactID {
		t.Fatalf("DocumentationMediaFact FactID = %q, want %q", gotFactID, wantFactID)
	}
}

func TestStableIDMatchesSDKIdentity(t *testing.T) {
	t.Parallel()

	doc := DocumentPayload{
		SourceID: "src-1", DocumentID: "doc:1", ExternalID: "ext-1", RevisionID: "rev-1",
	}
	wantDoc := identity.StableID(DocumentFactKind, map[string]any{
		"source_id": doc.SourceID, "document_id": doc.DocumentID,
		"external_id": doc.ExternalID, "revision_id": doc.RevisionID,
	})
	if got := DocumentStableID(doc); got != wantDoc {
		t.Fatalf("DocumentStableID = %q, want %q", got, wantDoc)
	}

	sec := SectionPayload{
		DocumentID: "doc:1", RevisionID: "rev-1", SectionID: "ocr:1",
		SectionAnchor: "ocr-region-1", OrdinalPath: []int{1},
		TextHash: "sha256:aaa", ExcerptHash: "sha256:bbb",
	}
	wantSec := identity.StableID(SectionFactKind, map[string]any{
		"document_id": sec.DocumentID, "revision_id": sec.RevisionID,
		"section_id": sec.SectionID, "section_anchor": sec.SectionAnchor,
		"ordinal_path": sec.OrdinalPath, "text_hash": sec.TextHash,
		"excerpt_hash": sec.ExcerptHash,
	})
	if got := SectionStableID(sec); got != wantSec {
		t.Fatalf("SectionStableID = %q, want %q", got, wantSec)
	}
}

func TestEncodeDocumentGolden(t *testing.T) {
	t.Parallel()

	got, err := EncodeDocument(DocumentPayload{
		SourceID:     "src-1",
		DocumentID:   "doc:1",
		ExternalID:   "ext-1",
		RevisionID:   "rev-1",
		Title:        "Runbook",
		DocumentType: "image",
		Format:       "image_ocr",
		Language:     "en",
		Labels:       []string{"ops"},
		OwnerRefs: []OwnerRef{{
			Kind: strPtr("user"), ID: strPtr("u1"), DisplayName: strPtr("Ada"),
		}},
		ACLSummary: &ACLSummary{
			Visibility: strPtr("private"), ReaderGroups: []string{"g1"},
			HasInherited: boolPtrOf(true),
		},
		SourceMetadata: map[string]string{"ocr_status": "completed"},
		ContentHash:    "sha256:deadbeef",
	})
	if err != nil {
		t.Fatalf("EncodeDocument: %v", err)
	}
	want := map[string]any{
		"source_id":     "src-1",
		"document_id":   "doc:1",
		"external_id":   "ext-1",
		"revision_id":   "rev-1",
		"title":         "Runbook",
		"document_type": "image",
		"format":        "image_ocr",
		"language":      "en",
		"labels":        []any{"ops"},
		"owner_refs": []any{
			map[string]any{"kind": "user", "id": "u1", "display_name": "Ada"},
		},
		"acl_summary": map[string]any{
			"visibility": "private", "reader_groups": []any{"g1"}, "has_inherited": true,
		},
		"source_metadata": map[string]any{"ocr_status": "completed"},
		"content_hash":    "sha256:deadbeef",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("EncodeDocument =\n%#v\nwant\n%#v", got, want)
	}
}

func TestEncodeSectionGolden(t *testing.T) {
	t.Parallel()

	got, err := EncodeSection(SectionPayload{
		DocumentID:       "doc:1",
		RevisionID:       "rev-1",
		SectionID:        "ocr:1",
		SectionAnchor:    "ocr-region-1",
		HeadingText:      "Deploy",
		OrdinalPath:      []int{1, 2},
		Content:          "Deploy service",
		ContentFormat:    "text/plain",
		TextHash:         "sha256:aaa",
		SourceMetadata:   map[string]string{"engine": "ocr"},
		ContainsWarnings: true,
	})
	if err != nil {
		t.Fatalf("EncodeSection: %v", err)
	}
	want := map[string]any{
		"document_id":       "doc:1",
		"revision_id":       "rev-1",
		"section_id":        "ocr:1",
		"section_anchor":    "ocr-region-1",
		"heading_text":      "Deploy",
		"ordinal_path":      []any{float64(1), float64(2)},
		"content":           "Deploy service",
		"content_format":    "text/plain",
		"text_hash":         "sha256:aaa",
		"source_metadata":   map[string]any{"engine": "ocr"},
		"contains_warnings": true,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("EncodeSection =\n%#v\nwant\n%#v", got, want)
	}
}

// An encoded payload must survive a JSON round trip unchanged: collectors
// emit it as JSON and the reducer decodes the same numbers and slices.
func TestEncodePayloadsJSONRoundTrip(t *testing.T) {
	t.Parallel()

	docMap, err := EncodeDocument(DocumentPayload{
		SourceID: "src-1", DocumentID: "doc:1", ExternalID: "ext-1", RevisionID: "rev-1",
		SourceMetadata: map[string]string{"ocr_status": "completed"},
	})
	if err != nil {
		t.Fatalf("EncodeDocument: %v", err)
	}
	secMap, err := EncodeSection(SectionPayload{
		DocumentID: "doc:1", RevisionID: "rev-1", SectionID: "ocr:1",
		OrdinalPath: []int{1}, Content: "hello",
	})
	if err != nil {
		t.Fatalf("EncodeSection: %v", err)
	}
	for name, payload := range map[string]map[string]any{"document": docMap, "section": secMap} {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("%s marshal: %v", name, err)
		}
		var back map[string]any
		if err := json.Unmarshal(raw, &back); err != nil {
			t.Fatalf("%s unmarshal: %v", name, err)
		}
		if !reflect.DeepEqual(back, payload) {
			t.Fatalf("%s round trip =\n%#v\nwant\n%#v", name, back, payload)
		}
	}
	if _, present := docMap["title"]; present {
		t.Fatal("empty optional title encoded, want omission")
	}
	if _, present := secMap["contains_warnings"]; present {
		t.Fatal("false contains_warnings encoded, want omission")
	}
}

func TestValidSourceConfidence(t *testing.T) {
	t.Parallel()

	for _, valid := range []SourceConfidence{
		SourceConfidenceObserved, SourceConfidenceReported,
		SourceConfidenceInferred, SourceConfidenceDerived,
	} {
		if !ValidSourceConfidence(valid) {
			t.Errorf("ValidSourceConfidence(%q) = false, want true", valid)
		}
	}
	for _, invalid := range []SourceConfidence{
		SourceConfidenceUnknown, "", "Observed", "guessed",
	} {
		if ValidSourceConfidence(invalid) {
			t.Errorf("ValidSourceConfidence(%q) = true, want false", invalid)
		}
	}
	if DocumentFactKind != "documentation_document" || SectionFactKind != "documentation_section" ||
		FactSchemaVersion != "1.0.0" || SectionFactSchemaVersion != "1.1.0" {
		t.Fatal("fact kind or schema version constants drifted")
	}
}

func TestEnvelopeScopeGenerationKeyAndClone(t *testing.T) {
	t.Parallel()

	env := Envelope{
		ScopeID: "scope-1", GenerationID: "gen-1",
		FactKind: DocumentFactKind, SchemaVersion: FactSchemaVersion,
		SourceConfidence: SourceConfidenceObserved,
		ObservedAt:       time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC),
		Payload: map[string]any{
			"document_id": "doc:1",
			"nested":      map[string]any{"items": []any{"a", "b"}},
		},
		SourceRef: Ref{ScopeID: "scope-1", GenerationID: "gen-1", FactKey: "stable-1"},
	}
	if got := env.ScopeGenerationKey(); got != "scope-1:gen-1" {
		t.Fatalf("Envelope.ScopeGenerationKey = %q, want scope-1:gen-1", got)
	}
	if got := env.SourceRef.ScopeGenerationKey(); got != "scope-1:gen-1" {
		t.Fatalf("Ref.ScopeGenerationKey = %q, want scope-1:gen-1", got)
	}

	clone := env.Clone()
	clone.Payload["document_id"] = "mutated"
	clone.Payload["nested"].(map[string]any)["items"].([]any)[0] = "mutated"
	if env.Payload["document_id"] != "doc:1" {
		t.Fatalf("clone leaked into original payload: %v", env.Payload)
	}
	if env.Payload["nested"].(map[string]any)["items"].([]any)[0] != "a" {
		t.Fatalf("clone leaked into nested original payload: %v", env.Payload)
	}
	if got := (Envelope{}).Clone(); got.Payload != nil {
		t.Fatalf("nil-payload clone invented a payload: %v", got.Payload)
	}
}
