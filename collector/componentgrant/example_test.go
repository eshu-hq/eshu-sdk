// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package componentgrant_test

import (
	"fmt"
	"time"

	"github.com/eshu-hq/eshu-sdk/collector/componentgrant"
)

func ExampleEvaluateEmissionReason() {
	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	governed := componentgrant.DocumentationGovernedKinds()
	grants := []componentgrant.ProducerGrant{{
		ProducerID:     "dev.eshu.collector.document_import",
		Version:        "0.1.0",
		Kind:           "documentation_document",
		SchemaVersions: []string{"1.0.0"},
		Scope:          "documentation",
		ExpiresAt:      now.Add(time.Hour),
	}}

	allowed, isGoverned, reason := componentgrant.EvaluateEmissionReason(
		grants, governed, "dev.eshu.collector.document_import", "0.1.0",
		"documentation_document", "1.0.0", []string{"documentation"}, now,
	)
	fmt.Println(allowed, isGoverned, reason)

	// The same grant never authorizes the section kind it does not cover.
	allowed, isGoverned, reason = componentgrant.EvaluateEmissionReason(
		grants, governed, "dev.eshu.collector.document_import", "0.1.0",
		"documentation_section", "1.1.0", []string{"documentation"}, now,
	)
	fmt.Println(allowed, isGoverned, reason)
	// Output:
	// true true granted
	// false true no_matching_grant
}

func ExampleManifest_ValidateWithGrantsAt() {
	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)
	manifest := componentgrant.Manifest{
		APIVersion: "eshu.dev/v1alpha1",
		Kind:       "ComponentPackage",
		Metadata: componentgrant.Metadata{
			ID: "dev.eshu.collector.document_import", Name: "Document import",
			Publisher: "eshu-hq", Version: "0.1.0",
		},
		Spec: componentgrant.Spec{
			CompatibleCore: ">=0.0.5 <0.2.0",
			ComponentType:  componentgrant.ComponentTypeCollector,
			CollectorKinds: []string{"documentation"},
			Runtime: componentgrant.RuntimeContract{
				SDKProtocol: componentgrant.CollectorSDKProtocolV1Alpha1,
				Adapter:     componentgrant.RuntimeAdapterProcess,
			},
			Artifacts: []componentgrant.Artifact{{
				Platform: "linux/amd64",
				Image:    "ghcr.io/eshu-hq/eshu-collector-document-import@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			}},
			EmittedFacts: []componentgrant.FactFamily{{
				Kind: "documentation_document", PayloadSchemaRef: "documentation_document",
				SchemaVersions: []string{"1.0.0"}, SourceConfidence: []string{"observed"},
			}},
		},
	}
	grants := []componentgrant.ProducerGrant{{
		ProducerID: "dev.eshu.collector.document_import", Version: "0.1.0",
		Kind: "documentation_document", SchemaVersions: []string{"1.0.0"},
		Scope: "documentation", ExpiresAt: now.Add(time.Hour),
	}}

	err := manifest.ValidateWithGrantsAt(grants, componentgrant.DocumentationGovernedKinds(), now)
	fmt.Println(err)
	// Output: <nil>
}
