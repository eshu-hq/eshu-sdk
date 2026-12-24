// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package graph

import (
	"slices"
	"testing"
)

// The DDL halves of the core tests for this file (Neo4j-only FULLTEXT
// statement, RANGE guard exclusion) stay in core with the schema they
// pin. This SDK test pins the read-side contract core query code
// consumes: the constant values and the 27-label set in schema order.

func TestInfraSearchKeyConstants(t *testing.T) {
	t.Parallel()

	if InfraSearchKeyProperty != "infra_search_key" {
		t.Errorf("InfraSearchKeyProperty = %q", InfraSearchKeyProperty)
	}
	if InfraSearchOverflowProperty != "infra_search_ovf" {
		t.Errorf("InfraSearchOverflowProperty = %q", InfraSearchOverflowProperty)
	}
	if InfraSearchOverflowYes != "T" || InfraSearchOverflowNo != "F" {
		t.Errorf("overflow flags = %q/%q, want T/F", InfraSearchOverflowYes, InfraSearchOverflowNo)
	}
	if InfraSearchKeyMaxChars != 8000 {
		t.Errorf("InfraSearchKeyMaxChars = %d, want 8000", InfraSearchKeyMaxChars)
	}
	if InfraSearchKeyIndexName != "infra_search_key_ft" {
		t.Errorf("InfraSearchKeyIndexName = %q", InfraSearchKeyIndexName)
	}
}

func TestInfraSearchKeyLabelsPin(t *testing.T) {
	t.Parallel()

	want := []string{
		"CloudResource", "K8sResource", "KustomizeOverlay", "TerraformResource",
		"TerraformStateResource", "TerraformModule", "TerraformVariable",
		"TerraformOutput", "TerraformDataSource", "TerraformProvider",
		"TerraformLocal", "TerraformBackend", "TerraformImport",
		"TerraformMovedBlock", "TerraformRemovedBlock", "TerraformCheck",
		"TerraformLockProvider", "TerraformBlock", "TerragruntConfig",
		"TerragruntDependency", "CloudFormationResource", "ArgoCDApplication",
		"ArgoCDApplicationSet", "CrossplaneXRD", "CrossplaneComposition",
		"HelmChart", "HelmValues",
	}
	if got := InfraSearchKeyLabels(); !slices.Equal(got, want) {
		t.Fatalf("InfraSearchKeyLabels() = %v, want %v", got, want)
	}
}

// TestIsInfraSearchKeyLabel covers membership, a non-member, and copy
// semantics. (Copied verbatim from core.)
func TestIsInfraSearchKeyLabel(t *testing.T) {
	t.Parallel()

	if !IsInfraSearchKeyLabel("TerraformVariable") {
		t.Fatal("IsInfraSearchKeyLabel(TerraformVariable) = false, want true")
	}
	if IsInfraSearchKeyLabel("Function") {
		t.Fatal("IsInfraSearchKeyLabel(Function) = true, want false")
	}
	labels := InfraSearchKeyLabels()
	labels[0] = "Mutated"
	if InfraSearchKeyLabels()[0] == "Mutated" {
		t.Fatal("InfraSearchKeyLabels() returned the shared slice; want a copy")
	}
}
