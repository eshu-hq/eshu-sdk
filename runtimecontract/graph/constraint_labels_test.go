// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package graph

import (
	"slices"
	"testing"
)

// Adapted from core schema_id_constraint_test.go and
// schema_uid_constraint_test.go: core derives these sets from its DDL,
// so the SDK pins the resulting sets as literals. Any core DDL change
// that moves a set must update constraint_labels.go in the same port.

func TestHasIDUniquenessConstraintPin(t *testing.T) {
	t.Parallel()

	for _, label := range []string{"Repository", "Workload", "WorkloadInstance", "Endpoint"} {
		if !HasIDUniquenessConstraint(label) {
			t.Errorf("HasIDUniquenessConstraint(%q) = false, want true", label)
		}
	}
	for _, label := range []string{"Function", "File", "Directory", "Environment", "NoSuchLabel", "repository"} {
		if HasIDUniquenessConstraint(label) {
			t.Errorf("HasIDUniquenessConstraint(%q) = true, want false", label)
		}
	}
}

func TestIDUniquenessConstrainedLabelsPin(t *testing.T) {
	t.Parallel()

	want := []string{
		"AdvisoryGroup", "Attestation", "CIDeployment", "CIRun", "CloudAction",
		"Endpoint", "EvidenceArtifact", "Platform", "Repository",
		"SBOMDocument", "SecurityAlert", "Workload", "WorkloadInstance",
	}
	got := IDUniquenessConstrainedLabels()
	if !slices.Equal(got, want) {
		t.Fatalf("IDUniquenessConstrainedLabels() = %v, want %v", got, want)
	}
	got[0] = "Mutated"
	if IDUniquenessConstrainedLabels()[0] == "Mutated" {
		t.Error("IDUniquenessConstrainedLabels() shares its backing array with callers")
	}
}

func TestUIDUniquenessConstrainedLabelsPin(t *testing.T) {
	t.Parallel()

	for _, label := range []string{"CloudSecurityFinding", "KubernetesCrossplaneResource", "TrustedAdvisorCheck", "WorkItem"} {
		if !HasUIDUniquenessConstraint(label) {
			t.Errorf("HasUIDUniquenessConstraint(%q) = false, want true", label)
		}
	}
	for _, label := range []string{"Repository", "NoSuchLabel", "workitem"} {
		if HasUIDUniquenessConstraint(label) {
			t.Errorf("HasUIDUniquenessConstraint(%q) = true, want false", label)
		}
	}
	got := UIDUniquenessConstrainedLabels()
	if !slices.IsSorted(got) {
		t.Errorf("UIDUniquenessConstrainedLabels() not sorted: %v", got)
	}
	if len(got) != len(uidConstraintLabels) {
		t.Fatalf("UIDUniquenessConstrainedLabels() has %d labels, want %d (uidConstraintLabels)",
			len(got), len(uidConstraintLabels))
	}
	for _, label := range got {
		if !HasUIDUniquenessConstraint(label) {
			t.Errorf("enumerated label %q fails HasUIDUniquenessConstraint", label)
		}
	}
	got[0] = "Mutated"
	if UIDUniquenessConstrainedLabels()[0] == "Mutated" {
		t.Error("UIDUniquenessConstrainedLabels() shares its backing array with callers")
	}
}
