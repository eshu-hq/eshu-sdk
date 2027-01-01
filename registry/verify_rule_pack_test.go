// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry

import "testing"

func TestValidateAcceptsReviewedRulePackEntry(t *testing.T) {
	t.Parallel()

	report := Validate(Index{
		APIVersion: IndexAPIVersion,
		Kind:       IndexKind,
		Entries:    []Entry{validRulePackEntry()},
	})
	if !report.Valid {
		t.Fatalf("Validate() valid = false, issues = %+v", report.Issues)
	}
}

func TestValidateRejectsRulePackViolations(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		mutate    func(*Entry)
		wantField string
		wantCode  IssueCode
	}{
		{
			name: "unsigned rule pack",
			mutate: func(e *Entry) {
				e.Provenance.Signature = "sigstore:pending"
				e.CompatibilityBadge.SignatureStatus = SignatureStatusPending
				e.CompatibilityBadge.ProvenanceStatus = ProvenanceStatusPending
			},
			wantField: "entries[0].provenance.signature",
			wantCode:  IssueMissingProvenanceSignature,
		},
		{
			name: "publisher namespace spoof",
			mutate: func(e *Entry) {
				e.ComponentID = "evil.eshu-hq.x"
				e.Publisher = "eshu-hq"
			},
			wantField: "entries[0].componentId",
			wantCode:  IssueUngrantedNamespace,
		},
		{
			name: "ungranted namespace",
			mutate: func(e *Entry) {
				e.ComponentID = "dev.other.rulepack.s3-logs"
			},
			wantField: "entries[0].componentId",
			wantCode:  IssueUngrantedNamespace,
		},
		{
			name: "revoked installable rule pack",
			mutate: func(e *Entry) {
				e.Revocation.Revoked = true
				e.Installable = true
			},
			wantField: "entries[0].installable",
			wantCode:  IssueRevokedInstallable,
		},
		{
			name: "missing consumedFacts",
			mutate: func(e *Entry) {
				e.ConsumedFacts = nil
			},
			wantField: "entries[0].consumedFacts",
			wantCode:  IssueMissingMetadata,
		},
		{
			name: "blank consumedFact kind",
			mutate: func(e *Entry) {
				e.ConsumedFacts[0].Kind = " "
			},
			wantField: "entries[0].consumedFacts[0].kind",
			wantCode:  IssueMissingMetadata,
		},
		{
			name: "malformed consumedFact kind",
			mutate: func(e *Entry) {
				e.ConsumedFacts[0].Kind = "BAD/KIND"
			},
			wantField: "entries[0].consumedFacts[0].kind",
			wantCode:  IssueUnsupportedFactKind,
		},
		{
			name: "missing consumedFact schemaVersions",
			mutate: func(e *Entry) {
				e.ConsumedFacts[0].SchemaVersions = nil
			},
			wantField: "entries[0].consumedFacts[0].schemaVersions",
			wantCode:  IssueMissingMetadata,
		},
		{
			name: "blank schemaVersion",
			mutate: func(e *Entry) {
				e.ConsumedFacts[0].SchemaVersions = []string{"1.0.0", "  "}
			},
			wantField: "entries[0].consumedFacts[0].schemaVersions[1]",
			wantCode:  IssueMissingMetadata,
		},
		{
			name: "empty emittedGraph",
			mutate: func(e *Entry) {
				e.EmittedGraph = EmittedGraph{}
			},
			wantField: "entries[0].emittedGraph",
			wantCode:  IssueMissingMetadata,
		},
		{
			name: "wrong conformance schemaVersion",
			mutate: func(e *Entry) {
				e.Conformance.SchemaVersion = "eshu.extension.conformance.v1"
			},
			wantField: "entries[0].conformance.schemaVersion",
			wantCode:  IssueMissingConformanceProof,
		},
		{
			name: "collectorKinds on rule-pack",
			mutate: func(e *Entry) {
				e.CollectorKinds = []string{"aws"}
			},
			wantField: "entries[0].collectorKinds",
			wantCode:  IssueUnsupportedComponentType,
		},
		{
			name: "emittedFacts on rule-pack",
			mutate: func(e *Entry) {
				e.EmittedFacts = []FactClaim{{Kind: "custom.fact", SchemaVersions: []string{"1.0.0"}}}
			},
			wantField: "entries[0].emittedFacts",
			wantCode:  IssueUnsupportedComponentType,
		},
		{
			name: "delimiter in node label",
			mutate: func(e *Entry) {
				e.EmittedGraph.Nodes = []string{"S3Bucket;evil=1"}
			},
			wantField: "entries[0].emittedGraph.nodes[0]",
			wantCode:  IssueUnsupportedComponentType,
		},
		{
			name: "untrimmed edge label",
			mutate: func(e *Entry) {
				e.EmittedGraph.Edges = []string{" LOGS_TO "}
			},
			wantField: "entries[0].emittedGraph.edges[0]",
			wantCode:  IssueUnsupportedComponentType,
		},
		{
			name: "blank finding label",
			mutate: func(e *Entry) {
				e.EmittedGraph.Findings = []string{"   "}
			},
			wantField: "entries[0].emittedGraph.findings[0]",
			wantCode:  IssueMissingMetadata,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			entry := validRulePackEntry()
			tc.mutate(&entry)
			report := Validate(Index{
				APIVersion: IndexAPIVersion,
				Kind:       IndexKind,
				Entries:    []Entry{entry},
			})
			if report.Valid {
				t.Fatalf("Validate() valid = true for %s, want rejection", tc.name)
			}
			matched := false
			for _, issue := range report.Issues {
				if issue.Code == tc.wantCode && issue.Field == tc.wantField {
					matched = true
					break
				}
			}
			if !matched {
				t.Fatalf("Validate() issues = %+v, want code=%q field=%q", report.Issues, tc.wantCode, tc.wantField)
			}
		})
	}
}

func TestValidateRejectsReservedReducerEntry(t *testing.T) {
	t.Parallel()

	entry := validEntry()
	entry.ComponentType = ComponentTypeReducer
	report := Validate(Index{
		APIVersion: IndexAPIVersion,
		Kind:       IndexKind,
		Entries:    []Entry{entry},
	})
	if report.Valid {
		t.Fatal("Validate() valid = true, want reserved reducer rejection")
	}
	if !hasIssue(report.Issues, IssueReservedComponentType) {
		t.Fatalf("Validate() issues = %+v, want reserved_component_type", report.Issues)
	}
}

func validRulePackEntry() Entry {
	entry := validEntry()
	entry.ComponentID = "dev.example.rulepack.s3-logs"
	entry.Publisher = "example"
	entry.ComponentType = ComponentTypeRulePack
	entry.CollectorKinds = nil
	entry.EmittedFacts = nil
	entry.ConsumedFacts = []FactClaim{{
		Kind:           "aws_resource",
		SchemaVersions: []string{"1.0.0"},
	}}
	entry.EmittedGraph = EmittedGraph{
		Nodes: []string{"S3Bucket"},
		Edges: []string{"LOGS_TO"},
	}
	entry.Conformance = ConformanceProof{
		SchemaVersion: CorrelationDSLConformanceSchema,
		Status:        "passed",
		ProofURI:      "https://github.com/example/rule-pack/actions/runs/1",
	}
	entry.CompatibilityBadge.ConformanceProofURI = entry.Conformance.ProofURI
	entry.CompatibilityBadge.ConformanceStatus = "passed"
	entry.CompatibilityBadge.RuntimeProtocol = CorrelationDSLConformanceSchema
	entry.CompatibilityBadge.Adapter = "bundle"
	return entry
}
