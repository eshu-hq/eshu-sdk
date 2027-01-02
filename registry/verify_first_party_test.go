// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry

import "testing"

func TestValidateAcceptsFirstPartyCoreAndSharedFactKinds(t *testing.T) {
	t.Parallel()

	aws := firstPartyCollectorEntry("dev.eshu.collector.aws-cloud", "aws", "eshu_dp_aws_cloud_collector_", []string{
		"aws_resource",
		"observability.source_instance",
	})
	grafana := firstPartyCollectorEntry("dev.eshu.collector.grafana", "grafana", "eshu_dp_grafana_", []string{
		"observability.source_instance",
		"observability.dashboard",
	})

	opts := Options{
		ReservedFactKinds: func(kind string) bool {
			return kind == "aws_resource" || kind == "observability.source_instance" || kind == "observability.dashboard"
		},
	}

	report := ValidateWithOptions(Index{
		APIVersion: IndexAPIVersion,
		Kind:       IndexKind,
		Entries:    []Entry{aws, grafana},
	}, opts)
	if !report.Valid {
		t.Fatalf("ValidateWithOptions(first-party) valid = false, issues = %+v", report.Issues)
	}
}

func TestValidateRejectsFirstPartyAbuseAndCommunityCollisions(t *testing.T) {
	t.Parallel()

	opts := Options{
		ReservedFactKinds: func(kind string) bool {
			return kind == "aws_resource" || kind == "observability.source_instance"
		},
	}

	t.Run("non-eshu-hq publisher cannot use first-party channel", func(t *testing.T) {
		t.Parallel()
		entry := firstPartyCollectorEntry("dev.acme.collector.aws", "aws", "acme_aws_", []string{"aws_resource"})
		entry.Publisher = "acme"
		report := ValidateWithOptions(Index{
			APIVersion: IndexAPIVersion,
			Kind:       IndexKind,
			Entries:    []Entry{entry},
		}, opts)
		if report.Valid {
			t.Fatal("ValidateWithOptions() valid = true, want rejection for non-eshu-hq first-party channel")
		}
		if !hasIssue(report.Issues, IssueUnsupportedChannel) {
			t.Fatalf("issues = %+v, want %q", report.Issues, IssueUnsupportedChannel)
		}
		if !hasIssue(report.Issues, IssueUnsupportedFactKind) {
			t.Fatalf("issues = %+v, want %q", report.Issues, IssueUnsupportedFactKind)
		}
	})

	t.Run("eshu-hq community-maintained entry still cannot claim core-owned fact kind", func(t *testing.T) {
		t.Parallel()
		entry := validEntry()
		entry.Publisher = "eshu-hq"
		entry.LifecycleChannel = ChannelCommunityMaintained
		entry.EmittedFacts[0].Kind = "aws_resource"
		report := ValidateWithOptions(Index{
			APIVersion: IndexAPIVersion,
			Kind:       IndexKind,
			Entries:    []Entry{entry},
		}, opts)
		if report.Valid {
			t.Fatal("ValidateWithOptions() valid = true, want rejection for non-first-party core-owned kind")
		}
		if !hasIssue(report.Issues, IssueUnsupportedFactKind) {
			t.Fatalf("issues = %+v, want %q", report.Issues, IssueUnsupportedFactKind)
		}
	})

	t.Run("first-party entry cannot duplicate fact kind within itself", func(t *testing.T) {
		t.Parallel()
		entry := firstPartyCollectorEntry("dev.eshu.collector.aws-cloud", "aws", "eshu_dp_aws_cloud_collector_", []string{
			"aws_resource",
			"aws_resource",
		})
		report := ValidateWithOptions(Index{
			APIVersion: IndexAPIVersion,
			Kind:       IndexKind,
			Entries:    []Entry{entry},
		}, opts)
		if report.Valid {
			t.Fatal("ValidateWithOptions() valid = true, want duplicate fact kind within single first-party entry")
		}
		if !hasIssue(report.Issues, IssueDuplicateFactKind) {
			t.Fatalf("issues = %+v, want %q", report.Issues, IssueDuplicateFactKind)
		}
	})

	t.Run("community entry cannot collide with first-party fact kind", func(t *testing.T) {
		t.Parallel()
		fp := firstPartyCollectorEntry("dev.eshu.collector.aws-cloud", "aws", "eshu_dp_aws_cloud_collector_", []string{
			"community.shared.fact",
		})
		comm := validEntry()
		comm.EmittedFacts[0].Kind = "community.shared.fact"
		for _, order := range []struct {
			name    string
			entries []Entry
		}{
			{"first-party then community", []Entry{fp, comm}},
			{"community then first-party", []Entry{comm, fp}},
		} {
			t.Run(order.name, func(t *testing.T) {
				t.Parallel()
				report := ValidateWithOptions(Index{
					APIVersion: IndexAPIVersion,
					Kind:       IndexKind,
					Entries:    order.entries,
				}, opts)
				if report.Valid {
					t.Fatal("ValidateWithOptions() valid = true, want duplicate fact kind against community entry")
				}
				if !hasIssue(report.Issues, IssueDuplicateFactKind) {
					t.Fatalf("issues = %+v, want %q", report.Issues, IssueDuplicateFactKind)
				}
			})
		}
	})
}

func firstPartyCollectorEntry(componentID, collectorKind, metricsPrefix string, kinds []string) Entry {
	entry := validEntry()
	entry.ComponentID = componentID
	entry.Publisher = "eshu-hq"
	entry.LifecycleChannel = ChannelFirstParty
	entry.CollectorKinds = []string{collectorKind}
	entry.Telemetry.MetricsPrefix = metricsPrefix
	entry.EmittedFacts = make([]FactClaim, 0, len(kinds))
	for _, kind := range kinds {
		entry.EmittedFacts = append(entry.EmittedFacts, FactClaim{
			Kind:             kind,
			SchemaVersions:   []string{"1.0.0"},
			SourceConfidence: []string{"reported"},
		})
	}
	return entry
}
