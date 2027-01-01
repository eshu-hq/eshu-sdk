// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry

import "testing"

func TestValidateAcceptsPublishedRevokedEntry(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		entry func() Entry
	}{
		{
			name: "published collector revoked",
			entry: func() Entry {
				entry := validEntry()
				entry.Installable = false
				entry.Revocation = Revocation{
					Revoked: true,
					Reason:  "key compromise",
				}
				entry.CompatibilityBadge.PolicyResult = PolicyResultRevoked
				return entry
			},
		},
		{
			name: "published rule-pack revoked",
			entry: func() Entry {
				entry := validRulePackEntry()
				entry.Installable = false
				entry.Revocation = Revocation{
					Revoked: true,
					Reason:  "publisher withdrew the pack",
				}
				entry.CompatibilityBadge.PolicyResult = PolicyResultRevoked
				return entry
			},
		},
		{
			name: "draft revoked seed",
			entry: func() Entry {
				entry := draftReadinessEntry()
				entry.Installable = false
				entry.Revocation = Revocation{
					Revoked: true,
					Reason:  "draft revoked seed",
				}
				entry.CompatibilityBadge.PolicyResult = PolicyResultRevoked
				return entry
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report := Validate(Index{
				APIVersion: IndexAPIVersion,
				Kind:       IndexKind,
				Entries:    []Entry{tt.entry()},
			})
			if !report.Valid || len(report.Issues) != 0 {
				t.Fatalf("Validate() valid = %v, issues = %+v, want valid with 0 issues", report.Valid, report.Issues)
			}
		})
	}
}

func TestValidateRejectsInconsistentRevocationAndPolicyResult(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		entry     func() Entry
		wantCode  IssueCode
		wantField string
	}{
		{
			name: "published revoked installable",
			entry: func() Entry {
				entry := validEntry()
				entry.Installable = true
				entry.Revocation = Revocation{Revoked: true, Reason: "key compromise"}
				entry.CompatibilityBadge.PolicyResult = PolicyResultRevoked
				return entry
			},
			wantCode:  IssueRevokedInstallable,
			wantField: "entries[0].installable",
		},
		{
			name: "published revoked with installable badge",
			entry: func() Entry {
				entry := validEntry()
				entry.Installable = false
				entry.Revocation = Revocation{Revoked: true, Reason: "key compromise"}
				entry.CompatibilityBadge.PolicyResult = PolicyResultInstallable
				return entry
			},
			wantCode:  IssueMissingCompatibilityBadge,
			wantField: "entries[0].compatibilityBadge.policyResult",
		},
		{
			name: "published revoked with missing_proof badge",
			entry: func() Entry {
				entry := validEntry()
				entry.Installable = false
				entry.Revocation = Revocation{Revoked: true, Reason: "key compromise"}
				entry.CompatibilityBadge.PolicyResult = PolicyResultMissingProof
				return entry
			},
			wantCode:  IssueMissingCompatibilityBadge,
			wantField: "entries[0].compatibilityBadge.policyResult",
		},
		{
			name: "published non-revoked with missing_proof badge",
			entry: func() Entry {
				entry := validEntry()
				entry.CompatibilityBadge.PolicyResult = PolicyResultMissingProof
				return entry
			},
			wantCode:  IssueMissingCompatibilityBadge,
			wantField: "entries[0].compatibilityBadge.policyResult",
		},
		{
			name: "published non-revoked with revoked badge",
			entry: func() Entry {
				entry := validEntry()
				entry.CompatibilityBadge.PolicyResult = PolicyResultRevoked
				return entry
			},
			wantCode:  IssueMissingCompatibilityBadge,
			wantField: "entries[0].compatibilityBadge.policyResult",
		},
		{
			name: "draft revoked installable",
			entry: func() Entry {
				entry := draftReadinessEntry()
				entry.Installable = true
				entry.Revocation = Revocation{Revoked: true, Reason: "revoked draft"}
				entry.CompatibilityBadge.PolicyResult = PolicyResultRevoked
				return entry
			},
			wantCode:  IssueRevokedInstallable,
			wantField: "entries[0].installable",
		},
		{
			name: "draft revoked with installable badge",
			entry: func() Entry {
				entry := draftReadinessEntry()
				entry.Installable = false
				entry.Revocation = Revocation{Revoked: true, Reason: "revoked draft"}
				entry.CompatibilityBadge.PolicyResult = PolicyResultInstallable
				return entry
			},
			wantCode:  IssueMissingCompatibilityBadge,
			wantField: "entries[0].compatibilityBadge.policyResult",
		},
		{
			name: "draft revoked with missing_proof badge",
			entry: func() Entry {
				entry := draftReadinessEntry()
				entry.Installable = false
				entry.Revocation = Revocation{Revoked: true, Reason: "revoked draft"}
				entry.CompatibilityBadge.PolicyResult = PolicyResultMissingProof
				return entry
			},
			wantCode:  IssueMissingCompatibilityBadge,
			wantField: "entries[0].compatibilityBadge.policyResult",
		},
		{
			name: "draft non-revoked with revoked badge",
			entry: func() Entry {
				entry := draftReadinessEntry()
				entry.CompatibilityBadge.PolicyResult = PolicyResultRevoked
				return entry
			},
			wantCode:  IssueMissingCompatibilityBadge,
			wantField: "entries[0].compatibilityBadge.policyResult",
		},
		{
			name: "published revoked still requires signed provenance",
			entry: func() Entry {
				entry := validEntry()
				entry.Installable = false
				entry.Revocation = Revocation{Revoked: true, Reason: "key compromise"}
				entry.CompatibilityBadge.PolicyResult = PolicyResultRevoked
				entry.Provenance.Signature = "sigstore:pending"
				entry.CompatibilityBadge.SignatureStatus = SignatureStatusPending
				entry.CompatibilityBadge.ProvenanceStatus = ProvenanceStatusPending
				return entry
			},
			wantCode:  IssueMissingProvenanceSignature,
			wantField: "entries[0].provenance.signature",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			report := Validate(Index{
				APIVersion: IndexAPIVersion,
				Kind:       IndexKind,
				Entries:    []Entry{tt.entry()},
			})
			if report.Valid {
				t.Fatalf("Validate() valid = true, want issue code %q on %q", tt.wantCode, tt.wantField)
			}
			if len(report.Issues) != 1 {
				t.Fatalf("Validate() issues = %+v, want exactly 1 issue (%q on %q)", report.Issues, tt.wantCode, tt.wantField)
			}
			if report.Issues[0].Code != tt.wantCode || report.Issues[0].Field != tt.wantField {
				t.Fatalf("Validate() issue = %+v, want code %q on field %q", report.Issues[0], tt.wantCode, tt.wantField)
			}
		})
	}
}
