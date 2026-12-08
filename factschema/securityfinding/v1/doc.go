// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package v1 defines the schema-version-1 typed payload structs for the
// "cloud_security_finding" fact kind (Contract System v1 §3.1,
// docs/internal/design/contract-system-v1.md), decoded through the parent
// factschema package's kind-keyed seam (decode.go, decode_securityfinding.go).
//
// CloudSecurityFinding is a provider-neutral contract covering normalized
// cloud security, posture, vulnerability, and health findings from sources
// such as AWS GuardDuty, AWS Security Hub, AWS Inspector, AWS Config, AWS
// Health, and future GCP/Azure finding feeds. DedupKey holds the canonical
// cross-service deduplication key (for example a GuardDuty finding ARN shared
// between direct GuardDuty collection and Security Hub ASFF so both feeds
// merge cleanly).
//
// Unlike legacy pre-typing migrated kinds that accept present-but-empty
// required strings, CloudSecurityFinding is a strict v1 contract enforced by
// factschema.DecodeCloudSecurityFinding: all nine required identity and
// classification strings must be present, non-null, and non-blank,
// SeverityLabel/RecordState/Category/WorkflowStatus must match their closed
// enums, SeverityScore must fall within 0..100, EventCount must be
// non-negative, and FirstSeenAt/LastSeenAt must parse as RFC3339 timestamps.
//
// Privacy and sanitization boundary: ActionSummary and ActorSummary carry
// sanitized metadata only (for example PrincipalARN and AccessKeyID) and must
// never declare fields for secret keys, tokens, credentials, or raw request
// payloads. The top-level JSON Schema remains open (additionalProperties: true)
// so collector boundary keys are permitted and ignored on decode.
package v1
