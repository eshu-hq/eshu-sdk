// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package telemetrycontract

// Log keys define the structured logging contract for terminal failures and
// retryable failure classification.
const (
	LogKeyScopeID      = "scope_id"
	LogKeyScopeKind    = "scope_kind"
	LogKeySourceSystem = "source_system"
	LogKeyGenerationID = "generation_id"
	// LogKeyFairnessKey carries the raw fairness key on spans and logs.
	// MetricDimensionFairnessKey names the only metric label allowed to
	// carry key values (the bounded top-N depth gauge).
	LogKeyFairnessKey            = "fairness_key"
	LogKeyRefusedGenerationID    = "refused_generation_id"
	LogKeyHealedGenerationID     = "healed_generation_id"
	LogKeyOutcome                = "outcome"
	LogKeyCollectorKind          = "collector_kind"
	LogKeyDomain                 = "domain"
	LogKeyPartitionKey           = "partition_key"
	LogKeyRequestID              = "request_id"
	LogKeyFailureClass           = "failure_class"
	LogKeyRefreshSkipped         = "refresh_skipped"
	LogKeyPipelinePhase          = "pipeline_phase"
	LogKeyAcceptanceScopeID      = "acceptance.scope_id"
	LogKeyAcceptanceUnitID       = "acceptance.unit_id"
	LogKeyAcceptanceSourceRunID  = "acceptance.source_run_id"
	LogKeyAcceptanceGenerationID = "acceptance.generation_id"
	LogKeyAcceptanceStaleCount   = "acceptance.stale_count"
	// LogKeyResourceFingerprint carries a deterministic hash of a raw cloud
	// or infrastructure resource identifier. Use it when an operator needs to
	// correlate logs without exposing ARNs, state addresses, or secret-shaped
	// resource names.
	LogKeyResourceFingerprint = "resource.fingerprint"
	// LogKeyResourceIdentityKind tells operators which identity shape produced
	// LogKeyResourceFingerprint. Closed values are emitted by
	// SafeResourceLogIdentity.
	LogKeyResourceIdentityKind = "resource.identity_kind"
	// LogKeyResourceType is a bounded resource family derived from a safe
	// prefix such as an AWS ARN resource prefix or Terraform resource type.
	LogKeyResourceType = "resource.type"

	// LogKeyDriftPriorConfigDepth is the effective prior-config-walk depth
	// bound applied when scanning prior repo-snapshot generations for
	// removed_from_config evidence. Emitted by the drift evidence loader so
	// operators can confirm the ESHU_DRIFT_PRIOR_CONFIG_DEPTH knob took effect.
	LogKeyDriftPriorConfigDepth = "depth"
	// LogKeyDriftPriorConfigAddresses is the count of unique resource addresses
	// found across all prior-config-snapshot generations within the depth window.
	// A lower-than-expected count here is the first signal that the window is
	// too narrow to catch a removal.
	LogKeyDriftPriorConfigAddresses = "prior_config_addresses"
	// LogKeyDriftStateOnlyAddresses is the count of addresses present in state
	// but absent from the current config snapshot. Includes both
	// removed_from_config candidates (promoted) and plain added_in_state
	// addresses (outside the depth window).
	LogKeyDriftStateOnlyAddresses = "state_only_addresses"
	// LogKeyDriftAddressesPromoted is the count of state-only addresses that
	// were found in the prior-config set and promoted to
	// PreviouslyDeclaredInConfig=true, enabling the classifier to emit
	// removed_from_config. The wire key intentionally matches the classifier
	// kind label so log lines and metric labels share the same terminology.
	LogKeyDriftAddressesPromoted = "addresses_promoted_to_removed_from_config"
	// LogKeyDriftMultiElementPrefix is the dot-path prefix at which a
	// multi-element repeated nested block was truncated to its first element by
	// either the state-loader flatten step
	// (storage/postgres/tfstate_drift_evidence_state_row.go) or the parser's
	// seenBlockTypes guard (parser/hcl/terraform_resource_attributes.go).
	// Operators read this to identify which allowlist entry would silently lose
	// drift signal once a multi-element entry lands. High-cardinality identifier;
	// stays in log attrs, never a metric label.
	LogKeyDriftMultiElementPrefix = "multi_element.prefix"
	// LogKeyDriftMultiElementCount is the number of elements present in a
	// truncated repeated block on the state-flatten side. Always >= 2 by
	// construction; singleton repeated blocks do not truncate. A higher value
	// means more drift signal was discarded by the first-wins policy. Only the
	// state-flatten emission carries this attr — the parser walker sees
	// duplicates one-at-a-time during recursion and cannot precount cheaply.
	LogKeyDriftMultiElementCount = "multi_element.count"
	// LogKeyDriftMultiElementSource identifies which truncation site emitted the
	// log. Closed enum: "parser_walk" (HCL walkBlockAttributes seenBlockTypes
	// guard) or "state_flatten" (Postgres flattenStateAttributes first-element
	// recursion). The two sources have different attr shapes (state side has
	// count, parser side does not); the source field disambiguates them.
	LogKeyDriftMultiElementSource = "multi_element.source"
	// LogKeyDriftCompositeResourceType is the Terraform resource type carried
	// alongside eshu_dp_drift_schema_unknown_composite_total log lines so an
	// operator reading either signal sees the same dimension key. Duplicates
	// the metric label's resource_type by intent — log lines must carry
	// enough context for a triage operator to pivot without re-reading the
	// counter export.
	LogKeyDriftCompositeResourceType = "resource_type"
	// LogKeyDriftCompositeAttributeKey is the high-cardinality attribute key
	// the streaming nested walker dropped. Stays in log attrs (never metric
	// labels) because attribute keys are unbounded across provider versions;
	// operators investigating a counter spike read this key to learn which
	// nested block disagrees with the bundle.
	LogKeyDriftCompositeAttributeKey = "attribute_key"
	// LogKeyDriftCompositePath is the source-prefixed walker path
	// (resources.*.attributes.<key>) where the composite-capture skip
	// happened. Anchors the log line to the parser surface that emitted it
	// so a future second emitter (e.g., reducer-side composite reasoning)
	// can carry the same key with a different prefix.
	LogKeyDriftCompositePath = "path"
	// LogKeyDriftCompositeError carries the walker's diagnostic error string
	// (errCompositeSchemaUnknown for "bundle behind reality" or a
	// walker-internal parse error for "state shape disagreed with schema").
	// Closed enum at the parser boundary; future emitters may add new
	// classes.
	LogKeyDriftCompositeError = "error"
	// LogKeyDriftCompositeReason is the closed-enum reason emitted on the
	// same log line as the eshu_dp_drift_schema_unknown_composite_total
	// counter's `reason` label so operators reading either signal see the
	// same value. The closed-enum values live in
	// terraformstate.CompositeCaptureSkipReason*.
	LogKeyDriftCompositeReason = "reason"
	// LogKeyLeaseTTLSeconds is a runner's configured partition-lease TTL,
	// in seconds. It is always the emitter's local configured value, never
	// another holder's remaining lease time. Sweep/cleanup cycle logs emit
	// it on completion (the TTL claimed at cycle start — there is no
	// renewal, so a slow cycle's `duration_seconds` can exceed it even on
	// success; compare the two fields before inferring ownership lasted
	// through completion) and on failure (the
	// TTL that would have guarded the cycle — the claim itself may have
	// errored before any lease was held — so operators pair a failure log
	// with its error before inferring anything about expiry, #7047). The
	// repo-dependency contention log emits the local claim TTL while
	// another owner holds the partition, and the lease-release-failure
	// warning emits the TTL after which the lease expires server-side
	// if the failed release left it held (#6747).
	LogKeyLeaseTTLSeconds = "lease_ttl_seconds"
)
