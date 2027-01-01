// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry

import "testing"

func TestValidateAcceptsReviewedEntry(t *testing.T) {
	t.Parallel()

	report := Validate(validIndex())
	if !report.Valid {
		t.Fatalf("Validate() valid = false, issues = %+v", report.Issues)
	}
}

func TestValidateWithOptionsRejectsReservedFactKinds(t *testing.T) {
	t.Parallel()

	index := validIndex()
	index.Entries[0].EmittedFacts[0].Kind = "community.reserved.resource"

	// Without reservation callback, a valid namespaced fact kind passes.
	if report := Validate(index); !report.Valid {
		t.Fatalf("Validate() without ReservedFactKinds valid = false, issues = %+v", report.Issues)
	}

	// With reservation callback, the reserved kind fails with IssueUnsupportedFactKind.
	report := ValidateWithOptions(index, Options{
		ReservedFactKinds: func(kind string) bool {
			return kind == "community.reserved.resource" || kind == "gcp_cloud_resource"
		},
	})
	if report.Valid {
		t.Fatal("ValidateWithOptions() valid = true, want reserved fact kind rejection")
	}
	if !hasIssue(report.Issues, IssueUnsupportedFactKind) {
		t.Fatalf("ValidateWithOptions() issues = %+v, want %q", report.Issues, IssueUnsupportedFactKind)
	}
}

func TestValidateRejectsRequiredIssueFixtures(t *testing.T) {
	t.Parallel()

	opts := Options{
		ReservedFactKinds: func(kind string) bool {
			return kind == "gcp_cloud_resource"
		},
	}

	tests := []struct {
		name string
		mut  func(*Index)
		code IssueCode
	}{
		{"wrong apiVersion", func(index *Index) { index.APIVersion = "other" }, IssueMissingMetadata},
		{"wrong kind", func(index *Index) { index.Kind = "Other" }, IssueMissingMetadata},
		{"empty entries", func(index *Index) { index.Entries = nil }, IssueMissingMetadata},
		{"missing component id", func(index *Index) { index.Entries[0].ComponentID = "" }, IssueMissingMetadata},
		{"missing publisher", func(index *Index) { index.Entries[0].Publisher = "" }, IssueMissingMetadata},
		{"missing version", func(index *Index) { index.Entries[0].Version = "" }, IssueMissingMetadata},
		{"duplicate component id", func(index *Index) { index.Entries = append(index.Entries, validEntry()) }, IssueDuplicateComponentID},
		{"duplicate fact kind", func(index *Index) {
			second := validEntry()
			second.ComponentID = "dev.eshu.collector.second"
			index.Entries = append(index.Entries, second)
		}, IssueDuplicateFactKind},
		{"missing manifest digest", func(index *Index) { index.Entries[0].ManifestDigest = "" }, IssueMissingMetadata},
		{"malformed manifest digest", func(index *Index) { index.Entries[0].ManifestDigest = "sha256:not-hex" }, IssueMalformedDigest},
		{"missing artifacts", func(index *Index) { index.Entries[0].Artifacts = nil }, IssueMissingMetadata},
		{"blank artifact image", func(index *Index) { index.Entries[0].Artifacts[0].Image = " " }, IssueMissingMetadata},
		{"mutable artifact tag", func(index *Index) { index.Entries[0].Artifacts[0].Image = "ghcr.io/eshu/example:latest" }, IssueMutableArtifactTag},
		{"malformed artifact digest", func(index *Index) { index.Entries[0].Artifacts[0].Image = "ghcr.io/eshu/example@sha256:short" }, IssueMalformedDigest},
		{"unsupported lifecycle channel", func(index *Index) { index.Entries[0].LifecycleChannel = "trusted" }, IssueUnsupportedChannel},
		{"unsupported component type", func(index *Index) { index.Entries[0].ComponentType = "plugin" }, IssueUnsupportedComponentType},
		{"missing review link", func(index *Index) { index.Entries[0].Review.PR = "" }, IssueMissingReviewLink},
		{"revoked installable entry", func(index *Index) {
			index.Entries[0].Revocation.Revoked = true
			index.Entries[0].Installable = true
		}, IssueRevokedInstallable},
		{"core-owned fact kind", func(index *Index) { index.Entries[0].EmittedFacts[0].Kind = "gcp_cloud_resource" }, IssueUnsupportedFactKind},
		{"empty emitted facts", func(index *Index) { index.Entries[0].EmittedFacts = nil }, IssueMissingMetadata},
		{"blank emitted fact kind", func(index *Index) { index.Entries[0].EmittedFacts[0].Kind = " " }, IssueMissingMetadata},
		{"padded emitted fact kind", func(index *Index) { index.Entries[0].EmittedFacts[0].Kind = " community.a.b " }, IssueUnsupportedFactKind},
		{"non-namespaced fact kind", func(index *Index) { index.Entries[0].EmittedFacts[0].Kind = "custom_observation" }, IssueUnsupportedFactKind},
		{"malformed namespaced fact kind", func(index *Index) { index.Entries[0].EmittedFacts[0].Kind = "Dev.Example/Resource" }, IssueUnsupportedFactKind},
		{"invalid schema version", func(index *Index) { index.Entries[0].EmittedFacts[0].SchemaVersions = []string{"one"} }, IssueUnsupportedSchemaVersion},
		{"padded source confidence", func(index *Index) { index.Entries[0].EmittedFacts[0].SourceConfidence = []string{" observed "} }, IssueUnsupportedSourceConfidence},
		{"unsupported source confidence", func(index *Index) { index.Entries[0].EmittedFacts[0].SourceConfidence = []string{"guessed"} }, IssueUnsupportedSourceConfidence},
		{"unknown source confidence", func(index *Index) { index.Entries[0].EmittedFacts[0].SourceConfidence = []string{"unknown"} }, IssueUnsupportedSourceConfidence},
		{"missing reducer consumer contract", func(index *Index) { index.Entries[0].ConsumerContracts.Reducer.Phases = nil }, IssueMissingConsumerContract},
		{"blank reducer consumer phase", func(index *Index) { index.Entries[0].ConsumerContracts.Reducer.Phases = []string{" "} }, IssueMissingConsumerContract},
		{"missing provenance signature", func(index *Index) { index.Entries[0].Provenance.Signature = "" }, IssueMissingProvenanceSignature},
		{"missing conformance schema", func(index *Index) { index.Entries[0].Conformance.SchemaVersion = "" }, IssueMissingConformanceProof},
		{"padded conformance schema", func(index *Index) { index.Entries[0].Conformance.SchemaVersion = " v1 " }, IssueMissingConformanceProof},
		{"missing conformance status", func(index *Index) { index.Entries[0].Conformance.Status = "" }, IssueMissingConformanceProof},
		{"missing conformance proof", func(index *Index) { index.Entries[0].Conformance.ProofURI = "" }, IssueMissingConformanceProof},
		{"failed conformance proof", func(index *Index) { index.Entries[0].Conformance.Status = "failed" }, IssueFailedConformanceProof},
		{"missing publication status", func(index *Index) { index.Entries[0].Publication.Status = "" }, IssueMissingMetadata},
		{"unsupported publication status", func(index *Index) { index.Entries[0].Publication.Status = "beta" }, IssueUnsupportedPublicationStatus},
		{"missing compatibility badge", func(index *Index) { index.Entries[0].CompatibilityBadge = CompatibilityBadge{} }, IssueMissingCompatibilityBadge},
		{"malformed badge digest", func(index *Index) { index.Entries[0].CompatibilityBadge.ManifestDigest = "sha256:bad" }, IssueMalformedDigest},
		{"mismatched badge compatibleCore", func(index *Index) { index.Entries[0].CompatibilityBadge.CompatibleCore = ">=9.9.9" }, IssueMissingCompatibilityBadge},
		{"mismatched badge proof uri", func(index *Index) { index.Entries[0].CompatibilityBadge.ConformanceProofURI = "https://other" }, IssueMissingConformanceProof},
		{"mismatched badge conformance status", func(index *Index) { index.Entries[0].CompatibilityBadge.ConformanceStatus = "failed" }, IssueFailedConformanceProof},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			index := validIndex()
			tt.mut(&index)
			report := ValidateWithOptions(index, opts)
			if report.Valid {
				t.Fatalf("ValidateWithOptions() valid = true, want issue code %q", tt.code)
			}
			if !hasIssue(report.Issues, tt.code) {
				t.Fatalf("ValidateWithOptions() issues = %+v, want code %q", report.Issues, tt.code)
			}
		})
	}
}

func TestValidateRejectsMissingRequiredEntryShape(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mut  func(*Index)
	}{
		{"compatible core", func(index *Index) { index.Entries[0].CompatibleCore = "" }},
		{"component type", func(index *Index) { index.Entries[0].ComponentType = "" }},
		{"collector kinds", func(index *Index) { index.Entries[0].CollectorKinds = nil }},
		{"fact schema versions", func(index *Index) { index.Entries[0].EmittedFacts[0].SchemaVersions = nil }},
		{"fact source confidence", func(index *Index) { index.Entries[0].EmittedFacts[0].SourceConfidence = nil }},
		{"telemetry prefix", func(index *Index) { index.Entries[0].Telemetry.MetricsPrefix = "" }},
		{"source repository", func(index *Index) { index.Entries[0].Source.Repository = "" }},
		{"provenance mode", func(index *Index) { index.Entries[0].Provenance.Mode = "" }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			index := validIndex()
			tt.mut(&index)
			report := Validate(index)
			if report.Valid {
				t.Fatalf("Validate() valid = true, want missing metadata issue")
			}
			if !hasIssue(report.Issues, IssueMissingMetadata) {
				t.Fatalf("Validate() issues = %+v, want missing metadata issue", report.Issues)
			}
		})
	}
}

func TestValidateAcceptsDraftReadinessAndRejectsPlaceholderPublished(t *testing.T) {
	t.Parallel()

	draftReport := Validate(Index{
		APIVersion: IndexAPIVersion,
		Kind:       IndexKind,
		Entries:    []Entry{draftReadinessEntry()},
	})
	if !draftReport.Valid {
		t.Fatalf("Validate(draft) valid = false, issues = %+v", draftReport.Issues)
	}

	tests := []struct {
		name string
		mut  func(*Entry)
		code IssueCode
	}{
		{"placeholder artifact digest", func(entry *Entry) {
			entry.Publication.Status = PublicationStatusPublished
		}, IssuePlaceholderPublicationMetadata},
		{"placeholder manifest digest", func(entry *Entry) {
			*entry = publishableReadinessEntry()
			entry.ManifestDigest = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
			entry.CompatibilityBadge.ManifestDigest = entry.ManifestDigest
		}, IssuePlaceholderPublicationMetadata},
		{"missing signed provenance", func(entry *Entry) {
			*entry = publishableReadinessEntry()
			entry.Provenance.Signature = "sigstore:pending"
			entry.CompatibilityBadge.SignatureStatus = SignatureStatusPending
			entry.CompatibilityBadge.ProvenanceStatus = ProvenanceStatusPending
		}, IssueMissingProvenanceSignature},
		{"non-installable published badge", func(entry *Entry) {
			*entry = publishableReadinessEntry()
			entry.CompatibilityBadge.PolicyResult = PolicyResultMissingProof
		}, IssueMissingCompatibilityBadge},
		{"badge artifact digest mismatch", func(entry *Entry) {
			*entry = publishableReadinessEntry()
			entry.CompatibilityBadge.ArtifactDigest = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
		}, IssueMissingCompatibilityBadge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			entry := draftReadinessEntry()
			tt.mut(&entry)
			report := Validate(Index{
				APIVersion: IndexAPIVersion,
				Kind:       IndexKind,
				Entries:    []Entry{entry},
			})
			if report.Valid {
				t.Fatalf("Validate() valid = true, want issue code %q", tt.code)
			}
			if !hasIssue(report.Issues, tt.code) {
				t.Fatalf("Validate() issues = %+v, want code %q", report.Issues, tt.code)
			}
		})
	}
}

func validIndex() Index {
	return Index{
		APIVersion: IndexAPIVersion,
		Kind:       IndexKind,
		Entries:    []Entry{validEntry()},
	}
}

func validEntry() Entry {
	return Entry{
		ComponentID:      "dev.eshu.collector.example",
		Publisher:        "eshu-hq",
		Version:          "0.1.0",
		LifecycleChannel: ChannelCommunityMaintained,
		Installable:      true,
		ManifestDigest:   "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		Artifacts: []ArtifactRef{{
			Image: "ghcr.io/eshu/example@sha256:abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
		}},
		CompatibleCore: ">=0.1.0",
		ComponentType:  ComponentTypeCollector,
		CollectorKinds: []string{"example"},
		EmittedFacts: []FactClaim{{
			Kind:             "community.example.resource",
			SchemaVersions:   []string{"v1.0.0"},
			SourceConfidence: []string{"observed"},
		}},
		ConsumerContracts: ConsumerContracts{
			Reducer: ReducerContract{Phases: []string{"community_extension"}},
		},
		Telemetry: Telemetry{MetricsPrefix: "eshu_extension_example"},
		Source:    SourceRef{Repository: "https://github.com/eshu-hq/example-extension"},
		Review:    ReviewRef{PR: "https://github.com/eshu-hq/eshu/pull/1904"},
		Provenance: Provenance{
			Required:  true,
			Mode:      "sigstore",
			Signature: "sigstore:sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		},
		Conformance: ConformanceProof{
			SchemaVersion: "eshu.extension.conformance.v1",
			Status:        "passed",
			ProofURI:      "https://github.com/eshu-hq/eshu/actions/runs/1234567890",
		},
		Publication: Publication{Status: PublicationStatusPublished},
		CompatibilityBadge: CompatibilityBadge{
			ManifestAPIVersion:  "eshu.dev/v1alpha1",
			ManifestDigest:      "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			CompatibleCore:      ">=0.1.0",
			ArtifactDigest:      "sha256:abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
			SignatureStatus:     SignatureStatusSigned,
			ProvenanceStatus:    ProvenanceStatusVerified,
			RuntimeProtocol:     "collector-sdk/v1alpha1",
			Adapter:             "process",
			ConformanceProofURI: "https://github.com/eshu-hq/eshu/actions/runs/1234567890",
			ConformanceStatus:   "passed",
			PolicyResult:        PolicyResultInstallable,
		},
	}
}

func draftReadinessEntry() Entry {
	return Entry{
		ComponentID:      "dev.eshu.examples.pagerduty",
		Publisher:        "eshu-hq",
		Version:          "0.1.0",
		LifecycleChannel: ChannelExperimental,
		Installable:      false,
		ManifestDigest:   "sha256:931054e589cd0426749be92cd988bb53ebce4832593eb4c19049275987025621",
		Artifacts: []ArtifactRef{{
			Image: "ghcr.io/eshu-hq/examples/pagerduty-reference-collector@sha256:1111111111111111111111111111111111111111111111111111111111111111",
		}},
		CompatibleCore: ">=0.0.5 <0.2.0",
		ComponentType:  ComponentTypeCollector,
		CollectorKinds: []string{"pagerduty"},
		EmittedFacts: []FactClaim{{
			Kind:             "dev.eshu.examples.pagerduty.incident",
			SchemaVersions:   []string{"1.0.0"},
			SourceConfidence: []string{"reported"},
		}},
		ConsumerContracts: ConsumerContracts{
			Reducer: ReducerContract{Phases: []string{"source_evidence_only:no_graph_truth"}},
		},
		Telemetry: Telemetry{MetricsPrefix: "eshu_dp_example_pagerduty_"},
		Source:    SourceRef{Repository: "https://github.com/eshu-hq/eshu/tree/main/examples/collector-extensions/pagerduty"},
		Review:    ReviewRef{PR: "https://github.com/eshu-hq/eshu/issues/3233"},
		Provenance: Provenance{
			Required:  true,
			Mode:      "sigstore",
			Signature: "sigstore:pending",
		},
		Conformance: ConformanceProof{
			SchemaVersion: "eshu.extension.conformance.v1",
			Status:        "passed",
			ProofURI:      "local://examples/collector-extensions/pagerduty/testdata/fixtures/complete-result.json",
		},
		Publication: Publication{Status: PublicationStatusDraft},
		CompatibilityBadge: CompatibilityBadge{
			ManifestAPIVersion:  "eshu.dev/v1alpha1",
			ManifestDigest:      "sha256:931054e589cd0426749be92cd988bb53ebce4832593eb4c19049275987025621",
			CompatibleCore:      ">=0.0.5 <0.2.0",
			ArtifactDigest:      "sha256:1111111111111111111111111111111111111111111111111111111111111111",
			SignatureStatus:     SignatureStatusPending,
			ProvenanceStatus:    ProvenanceStatusPending,
			RuntimeProtocol:     "collector-sdk/v1alpha1",
			Adapter:             "process",
			ConformanceProofURI: "local://examples/collector-extensions/pagerduty/testdata/fixtures/complete-result.json",
			ConformanceStatus:   "passed",
			PolicyResult:        PolicyResultMissingProof,
		},
	}
}

func publishableReadinessEntry() Entry {
	entry := draftReadinessEntry()
	entry.Publication.Status = PublicationStatusPublished
	entry.Artifacts[0].Image = "ghcr.io/eshu-hq/examples/pagerduty-reference-collector@sha256:5dc5d23fe8399f3593fbaccd2782764321b80e49aee2001619943c3a5f7c2877"
	entry.Provenance.Signature = "sigstore:sha256:5dc5d23fe8399f3593fbaccd2782764321b80e49aee2001619943c3a5f7c2877"
	entry.Conformance.ProofURI = "https://github.com/eshu-hq/eshu/actions/runs/3233"
	entry.CompatibilityBadge.ArtifactDigest = "sha256:5dc5d23fe8399f3593fbaccd2782764321b80e49aee2001619943c3a5f7c2877"
	entry.CompatibilityBadge.SignatureStatus = SignatureStatusSigned
	entry.CompatibilityBadge.ProvenanceStatus = ProvenanceStatusVerified
	entry.CompatibilityBadge.ConformanceProofURI = "https://github.com/eshu-hq/eshu/actions/runs/3233"
	entry.CompatibilityBadge.PolicyResult = PolicyResultInstallable
	return entry
}

func hasIssue(issues []Issue, code IssueCode) bool {
	for _, issue := range issues {
		if issue.Code == code {
			return true
		}
	}
	return false
}
