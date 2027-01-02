// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package factschema

// Canonical provider-neutral cloud family fact-kind identifiers. These dotted
// wire kinds unify core inventory, relationship, DNS, redaction-safe tag
// observation, and collection warning shapes across cloud providers without
// breaking existing provider-specific fact kinds.
const (
	// FactKindCloudResource is the "cloud.resource" fact kind.
	FactKindCloudResource = "cloud.resource"

	// FactKindCloudRelationship is the "cloud.relationship" fact kind.
	FactKindCloudRelationship = "cloud.relationship"

	// FactKindCloudDNSRecord is the "cloud.dns_record" fact kind.
	FactKindCloudDNSRecord = "cloud.dns_record"

	// FactKindCloudTagObservation is the "cloud.tag_observation" fact kind.
	FactKindCloudTagObservation = "cloud.tag_observation"

	// FactKindCloudWarning is the "cloud.warning" fact kind.
	FactKindCloudWarning = "cloud.warning"
)
