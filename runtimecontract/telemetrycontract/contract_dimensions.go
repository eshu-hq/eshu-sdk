// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package telemetrycontract

// Metric dimension keys define the stable labels used by the Go data-plane
// telemetry contract.
const (
	MetricDimensionScopeKind     = "scope_kind"
	MetricDimensionSource        = "source"
	MetricDimensionSourceSystem  = "source_system"
	MetricDimensionCollectorKind = "collector_kind"
	// MetricDimensionCollectorInstanceID labels per-family instruments with
	// the collector instance. The value space is the operator-configured
	// instance set, so it stays low-cardinality.
	MetricDimensionCollectorInstanceID = "collector_instance_id"
	// MetricDimensionClaimPriority labels fair-claim instruments with the
	// scheduler target-class rank (0-4, see schedule.TargetClassRank). The
	// value space is the closed rank set, so it stays low-cardinality.
	MetricDimensionClaimPriority = "claim_priority"
	// MetricDimensionClaimMode labels reducer live-lease-conflict deferrals
	// (#11081) with the closed claim path that deferred: "batch"
	// (ReducerQueue.ClaimBatch) or "single" (ReducerQueue.Claim). Derived
	// from the caller, never from row data.
	MetricDimensionClaimMode = "claim_mode"
	// MetricDimensionConstraint labels reducer live-lease-conflict deferrals
	// (#11081) with the closed unique index that rejected the claim:
	// "main" (fact_work_items_reducer_live_lease_uniq) or the retained closed
	// label "mirror" (retired with fact_work_item_leases in #12918 PR 3).
	// Derived from pgconn pgErr.ConstraintName, never from row data.
	MetricDimensionConstraint = "constraint"
	// MetricDimensionFairnessKey labels the bounded top-N per-key depth
	// gauge only (at most WorkflowFairnessTopKeys series per collector
	// family, enforced at the emission site). Raw fairness keys embed
	// account and provider identifiers and are otherwise unbounded: they
	// belong on spans and logs, never on any other metric label.
	MetricDimensionFairnessKey = "fairness_key"
	MetricDimensionDomain      = "domain"
	// MetricDimensionPacingSignal labels claim-pacing instruments (#8470)
	// with the engaging depth signal. The value space is the closed pair
	// "domain" / "global", so it stays low-cardinality.
	MetricDimensionPacingSignal = "pacing_signal"
	// MetricDimensionExecutionMode labels shared-edge write instruments
	// with the closed execution-mode set ("group", "artifact-sequential").
	// Producers must never use raw statement text or row data here.
	MetricDimensionExecutionMode = "execution_mode"
	MetricDimensionPartitionKey  = "partition_key"
	// MetricDimensionPartitionID labels per-(domain, partition) shared-projection
	// histograms with the numeric partition slot (0-based, bounded by
	// ESHU_SHARED_PROJECTION_PARTITION_COUNT). It is a small closed set (≤64
	// partitions by operator choice), never a raw intent id or scope id.
	MetricDimensionPartitionID  = "partition_id"
	MetricDimensionRunner       = "runner"
	MetricDimensionLookupResult = "lookup_result"
	MetricDimensionErrorType    = "error_type"
	MetricDimensionRepoSizeTier = "repo_size_tier"
	MetricDimensionSkipReason   = "skip_reason"
	MetricDimensionNodeType     = "node_type"
	// MetricDimensionNodeLabel labels graph maintenance metrics with a closed
	// Cypher label such as Repository, Platform, or EvidenceArtifact. Producers
	// must never use raw node ids, names, paths, or provider locators here.
	MetricDimensionNodeLabel = "node_label"
	// MetricDimensionAgeBucket labels active-generation gauges with a closed
	// activation-age bucket (fresh, aging, draining, stuck). Producers must
	// never use raw scope ids, generation ids, or timestamps here.
	MetricDimensionAgeBucket  = "age_bucket"
	MetricDimensionEdgeType   = "edge_type"
	MetricDimensionWritePhase = "write_phase"
	MetricDimensionOutcome    = "outcome"
	// MetricDimensionStatement labels the per-statement impact write-transaction
	// histogram (#11430) with the closed 14-member set: conflict_lock,
	// suppression_diff, affected_product_diff, admission, stored_read, fact_insert,
	// supports_upsert, winners_capture, retract, supports_delete, recovery_read,
	// pass_state, go_evidence_close, commit — never a raw statement, scope,
	// generation, CVE, fact id or repository.
	MetricDimensionStatement = "statement"
	// MetricDimensionAdvisoryType labels the GHSA rolling-window signals
	// (#10037) with the closed advisory type: reviewed or malware.
	// Producers must never use raw scope ids or window bounds here.
	MetricDimensionAdvisoryType = "advisory_type"
	// MetricDimensionPhase labels the delta-baseline fence counter (#7319)
	// with the closed phase that decided: preflight or ack. The
	// package-consumption scope-rebuild counter (#7663) uses it for its
	// closed pass phase: initial or dirty_repair. The keyed winners tick
	// (#9975) uses it for its closed tick phase, the
	// SupplyChainImpactWinnersPhase* constants.
	MetricDimensionPhase = "phase"
	// MetricDimensionWriter labels the Repository stub-creation counter
	// (#7446) with the closed shared-edge writer: repo_dependency or
	// submodule_pin.
	MetricDimensionWriter = "writer"
	// MetricDimensionDirection labels the retired-relationship counter
	// (#7324 item: per-direction split) with the closed direction of the
	// dropped edge from the retired Repository: incoming or outgoing.
	// Producers must never use raw relationship types here; those stay in
	// the log's capped per-type map.
	MetricDimensionDirection = "direction"
	// MetricDimensionEdgeClass labels the retired-relationship counter
	// (#7324 item: per-type split) with the closed owner family derived
	// from the dropped edge's evidence_source: projector (projector/*),
	// reducer (any other present source), or other (missing source).
	MetricDimensionEdgeClass = "class"
	// MetricDimensionState labels the repository selection scope gauge
	// (#7625) with the closed selection state: selected, not_listed_pending,
	// not_listed, archived_excluded, or rule_excluded.
	MetricDimensionState = "state"
	// MetricDimensionSelectorKind labels the repository selection evaluation
	// counter (#7625, #7765) with the closed selector kind: github_org,
	// explicit, or gitlab_group.
	MetricDimensionSelectorKind = "selector_kind"
	// MetricDimensionClassification labels the repository selection probe
	// counter and classification gauge (#8454) with the closed upstream
	// classification: transferred, renamed, still_present,
	// not_found_or_inaccessible, kept_prior (counter only), or unclassified
	// (gauge only).
	MetricDimensionClassification = "classification"
	// MetricDimensionGuardrail labels counters for bounded guardrail classes
	// that are not admission or correlation outcomes.
	MetricDimensionGuardrail = "guardrail"
	// MetricDimensionPolicyID labels bounded policy counters, such as search
	// decay scoring decisions, with a configured low-cardinality policy token.
	MetricDimensionPolicyID = "policy_id"
	// MetricDimensionEvidenceClass labels search and evaluation counters with a
	// closed evidence family such as ci_run, deployment_event, or
	// relationship_candidate.
	MetricDimensionEvidenceClass = "evidence_class"
	MetricDimensionBackendKind   = "backend_kind"
	// MetricDimensionConfidence labels reducer read-model metrics with a closed
	// confidence enum such as exact, partial, or unknown.
	MetricDimensionConfidence = "confidence"
	// MetricDimensionRiskType labels posture-observation metrics with bounded
	// risk classes, never raw principal, role, path, or policy identifiers.
	MetricDimensionRiskType = "risk_type"
	// MetricDimensionSeverity labels posture-observation metrics with bounded
	// operator severity classes.
	MetricDimensionSeverity = "severity"
	MetricDimensionResult   = "result"
	MetricDimensionReason   = "reason"
	MetricDimensionKind     = "kind"
	MetricDimensionAction   = "action"
	// MetricDimensionLinkKind labels changed-since link metrics with the
	// closed link kind (root, incremental, none).
	MetricDimensionLinkKind = "link_kind"
	// MetricDimensionMCPMethod labels eshu_dp_mcp_transport_auth_denied_total
	// with the bounded JSON-RPC method a denied MCP transport request named
	// (initialize, tools/list, tools/call, ping, notifications/initialized,
	// "sse", "other", or "unknown"), never a raw unbounded string parsed from
	// an unauthenticated request body.
	MetricDimensionMCPMethod = "mcp_method"
	// MetricDimensionMCPTransportAuthDenyReason labels
	// eshu_dp_mcp_transport_auth_denied_total with the closed enum of why the
	// MCP transport refused a request, which an operator has to read before
	// deciding whether anything is wrong at all:
	//   - unauthenticated: no credential, or one that did not resolve. This is
	//     the series to watch for credential stuffing and catalog enumeration.
	//   - session_principal_mismatch: a valid credential posted into an SSE
	//     session a different principal opened.
	//   - route_policy: a credential that authenticated and was then refused
	//     by route admission -- an all-scope bearer on GET /sse or
	//     POST /mcp/message under hosted_multi_tenant or an unrecognized
	//     governance mode, where its grant predicate would go inert and the
	//     read would cross tenants. The deployment is behaving as configured;
	//     the remedy is a narrower credential or hosted_single_tenant, never a
	//     credential reset.
	// The string value is "reason" -- the same short label as
	// MetricDimensionReason, which the metricDimensionKeys registry
	// deduplicates on -- but the constant exists so this counter's closed
	// vocabulary is anchored to the contract. The producer is the eshu-mcp
	// satellite's transport-auth layer since #13258 retired the in-tree MCP
	// transport; core keeps the label contract so dashboards and alerts keep
	// one vocabulary.
	MetricDimensionMCPTransportAuthDenyReason = "reason"
	// MetricDimensionAuthPath labels every eshu_dp_gcp_freshness_events_total
	// series with a bounded four-value enum: "shared_token" or "oidc" (the
	// webhook listener's accepted auth path that authenticated the inbound
	// push), "none" (the webhook listener rejected the request — neither path
	// matched), or "n/a" (AuthPathNotApplicable: the coordinator's downstream
	// handoff loop, which has no request to authenticate, and the webhook
	// intake host, which is not the provider-authenticating hop). Every producer of this counter MUST set
	// this label so all series share one label set; producers must never use
	// a raw header, token, or claim value here.
	MetricDimensionAuthPath  = "auth_path"
	MetricDimensionProvider  = "provider"
	MetricDimensionEventKind = "event_kind"
	MetricDimensionDecision  = "decision"
	MetricDimensionStatus    = "status"
	MetricDimensionOperation = "operation"
	// MetricDimensionScopeClass labels scoped content-search metrics with the
	// scope shape that ran: "single" (one repository) or "multi" (a set).
	// Derived from the operation, never from repo ids.
	MetricDimensionScopeClass = "scope_class"
	// MetricDimensionPatternClass labels scoped content-search metrics with
	// the pattern shape that ran: "trigram", "no_trigram", "short", or
	// "wildcard". Derived from the raw pattern by
	// query.scopedSearchPatternClass; the label carries the class only, never
	// the pattern text.
	MetricDimensionPatternClass = "pattern_class"
	// MetricDimensionGate labels graph-write backpressure metrics with the
	// permit-pool class a write drew from: "canonical" (canonical,
	// handler-edge, shared-projection, secrets/IAM, orphan-sweep, and
	// materializer writes), "semantic" (the semantic entity write path), or
	// "aggregate" (the legacy-only-mode outer pool that bounds the combined
	// canonical+semantic total to the legacy ceiling; only emits while neither
	// per-class env is set). Splitting the pool by gate is issue #4448: before
	// the split, a slow semantic write could starve canonical writes (and vice
	// versa) because both drew from one shared permit pool (head-of-line
	// blocking). The value space is this closed three-member set plus
	// "unknown" as the coercion target for any out-of-vocabulary value a
	// future call-site mistake might pass (see
	// graphbackpressure.IsValidGateName); it must never carry a raw operation
	// or statement name.
	MetricDimensionGate    = "gate"
	MetricDimensionService = "service"
	// MetricDimensionErrorClass labels counters with a decoded aws_warning
	// error class (throttled, network_timeout, access_denied,
	// permission_denied, not_found, loader_error). The class set is closed,
	// so it stays low-cardinality; provider error codes are never used.
	MetricDimensionErrorClass     = "error_class"
	MetricDimensionAccount        = "account"
	MetricDimensionRegion         = "region"
	MetricDimensionMediaFamily    = "media_family"
	MetricDimensionArtifactFamily = "artifact_family"
	MetricDimensionEcosystem      = "ecosystem"
	MetricDimensionStatusClass    = "status_class"
	// MetricDimensionRoute labels per-endpoint API/MCP request metrics with the
	// matched route pattern (e.g. "GET /api/v0/iac/resources"). The value space
	// is the fixed set of registered routes, so it stays low-cardinality; raw
	// request paths with identifiers are never used.
	MetricDimensionRoute        = "route"
	MetricDimensionFailureClass = "failure_class"
	// MetricDimensionAttempt labels deferral-classification counters with the
	// reducer attempt bucket that produced the verdict ("1", "2", "3plus").
	// Producers MUST use AttemptBucketForCount; raw attempt numbers are not
	// allowed. The bucket set is closed, so it stays low-cardinality.
	MetricDimensionAttempt = "attempt"
	// MetricDimensionOrigin labels the advisory-group projection
	// winners-watermark wait verdicts (#11080) with the closed advisory
	// origin the verdict attributes to: "nvd" for CVE-class groups,
	// "ghsa" for GHSA-class groups, "other" for anything else. Producers
	// MUST pass one of the three closed values; raw advisory or group ids
	// are never allowed.
	MetricDimensionOrigin   = "origin"
	MetricDimensionFactKind = "fact_kind"
	// MetricDimensionSourceFileKind labels content-entity emission counters with
	// a bounded classification of the originating source file:
	//   "code"             — ordinary source file parsed by the language engine
	//   "package_manifest" — dependency manifest or lockfile (go.mod, package-lock.json, Cargo.lock, etc.)
	//   "config"           — infra / config artifact (Dockerfile, Terraform, Helm, etc.)
	//   "other"            — any other artifact type returned by the parser
	//
	// This dimension lets operators distinguish a content_entity explosion caused
	// by a lockfile parser from normal code-entity growth without manual SQL.
	// Cardinality is bounded: producers MUST use the SourceFileKind* constants.
	MetricDimensionSourceFileKind = "source_file_kind"
	// MetricDimensionBootstrapPhase labels bootstrap pipeline phase duration
	// histograms with a bounded phase name from the BootstrapPhase* set.
	// Producers MUST use those constants; raw stage strings are not allowed.
	MetricDimensionBootstrapPhase = "bootstrap_phase"
	// MetricDimensionResourceScope labels Kubernetes live collection metrics
	// with a bounded resource scope such as namespaces, pods, deployments, or
	// services. It is a closed enum of resource families, never namespace or
	// object names, so it stays low-cardinality.
	MetricDimensionResourceScope = "resource_scope"
	MetricDimensionDocumentType  = "document_type"
	// MetricDimensionSafeLocatorHash labels Terraform-state metrics with the
	// scope-level safe locator hash so operators can group counters per state
	// without exposing bucket names, S3 keys, or local paths.
	MetricDimensionSafeLocatorHash = "safe_locator_hash"
	// MetricDimensionWarningKind labels Terraform-state warning metrics with
	// the warning category (state_in_vcs, state_too_large, output_value_dropped,
	// etc.) emitted by the streaming parser.
	MetricDimensionWarningKind = "warning_kind"
	// MetricDimensionPack labels correlation metrics with the rule-pack
	// identifier (e.g. "terraform_config_state_drift"). The value space is the
	// fixed set of pack names registered through FirstPartyRulePacks().
	MetricDimensionPack = "pack"
	// MetricDimensionRule labels correlation metrics with one rule name from
	// the rule pack (e.g. "match-config-against-state"). Cardinality is
	// bounded by the rule count in each pack.
	MetricDimensionRule = "rule"
	// MetricDimensionDriftKind labels drift-detection metrics with the closed
	// enum of drift kinds: added_in_state, added_in_config, attribute_drift,
	// removed_from_state, removed_from_config.
	MetricDimensionDriftKind = "drift_kind"
	// MetricDimensionDriftUnresolvedModuleReason labels
	// eshu_dp_drift_unresolved_module_calls_total with the closed enum of
	// reasons the drift loader could not resolve a Terraform module call's
	// source to a local directory under the same repo snapshot:
	// external_registry, external_git, external_archive, cross_repo_local,
	// cycle_detected, depth_exceeded, module_renamed. The string value is
	// "reason" — same short label as MetricDimensionReason but the constant
	// exists so the drift counter's semantic dimension is anchored to this contract and
	// future contributors can find every counter that uses it via
	// grep-by-constant. Referenced from
	// go/internal/storage/postgres/tfstate/drift_evidence_module_prefix.go.
	MetricDimensionDriftUnresolvedModuleReason = "reason"
	// MetricDimensionResourceType labels
	// eshu_dp_drift_schema_unknown_composite_total with the Terraform resource
	// type (e.g. "aws_s3_bucket") whose composite attribute the streaming
	// nested walker dropped or refused before capture. Cardinality is bounded
	// by the schema bundle; the high-cardinality attribute_key stays in summary
	// warning facts and structured logs; metric labels must stay
	// low-cardinality.
	MetricDimensionResourceType = "resource_type"
	// MetricDimensionCompositeSkipReason labels
	// eshu_dp_drift_schema_unknown_composite_total with a closed enum that
	// disambiguates why the streaming nested walker dropped a composite. The
	// cases carry different operator signals:
	//   - schema_unknown: the resolver does not recognize the (resource_type,
	//     attribute_key) pair; refresh the provider-schema bundle.
	//   - shape_mismatch: the resolver recognizes the pair, but the state
	//     JSON shape disagreed with the schema and the walker bailed mid-walk;
	//     investigate the state file and the walker error.
	//   - known_sensitive_key: the redaction policy classified the top-level
	//     composite source path as sensitive before the walker started.
	//   - unknown_redaction_ruleset or unknown_field_kind: redaction policy
	//     setup was incomplete or unsafe, so the parser failed closed.
	// Cardinality is bounded by the closed enum. The closed-enum values live
	// in terraformstate.CompositeCaptureSkipReason* and producers MUST use
	// those constants.
	//
	// The wire key intentionally shares the "reason" string with
	// MetricDimensionReason and MetricDimensionDriftUnresolvedModuleReason
	// because the metricDimensionKeys() registry deduplicates on the wire
	// label; the constant exists so the composite counter's semantic
	// dimension is anchored to this contract and grep-by-constant locates
	// every counter that uses it.
	MetricDimensionCompositeSkipReason = "reason"
	// MetricDimensionRelationshipType labels the AWS relationship edge
	// projection counter (eshu_dp_aws_relationship_edges_total) with the AWS
	// relationship type (e.g. "USES_KMS_KEY", "ATTACHED_TO_VPC"). Cardinality is
	// bounded by the closed set of relationship types the scanner fleet emits.
	MetricDimensionRelationshipType = "relationship_type"
	// MetricDimensionJoinMode labels the AWS relationship edge projection counter
	// with the closed enum of target resolution modes the in-memory join index
	// uses: arn, bare_id, correlation_anchor, or unresolved when no endpoint was
	// found. It lets an operator answer "which join mode is losing edges, and is
	// it because the target service was not scanned in this scope?" at 3 AM.
	MetricDimensionJoinMode = "join_mode"
	// MetricDimensionOwnershipFamily labels graphowner's per-writer-family
	// signals with a closed enum of writer names. Two independent closed sets
	// share this key (the metricDimensionKeys registry dedupes on the wire
	// label, matching MetricDimensionReason's documented sharing convention):
	// the #5007 cross-scope ownership contention counter
	// (eshu_dp_cross_scope_ownership_contended_rows_total) uses cloud_resource,
	// ec2_instance, kubernetes_workload; the #5101 lock-only gate locked-rows
	// counter and lock-wait histogram
	// (eshu_dp_lock_only_gate_locked_rows_total,
	// eshu_dp_lock_only_gate_lock_wait_seconds) use rds_posture,
	// ec2_internet_exposure, ec2_block_device_kms_posture,
	// s3_internet_exposure, ec2_instance_identity, indirect_exposure,
	// cloudflare_node_properties. It lets an operator answer
	// "which node family is losing cross-scope contention, or generating
	// lock-only gating volume/wait, and how often?" at 3 AM. The #12258
	// supply-chain graph counter (eshu_dp_supply_chain_graph_writes_total)
	// reuses it for sbom_attestation_graph, cicd_graph,
	// security_alert_graph, and advisory_group_impact. The #12263 graph
	// bridge counter (eshu_dp_graph_bridge_writes_total) reuses it for
	// work_item_graph, incident_work_item_tracking,
	// documentation_document_graph, and incident_security_finding.
	MetricDimensionOwnershipFamily = "family"
	// MetricDimensionCoverageSignal labels the observability coverage correlation
	// counter (eshu_dp_observability_coverage_correlations_total) with the closed
	// enum of coverage signal classes: alarm, composite_alarm, dashboard,
	// datasource, folder, alert_rule, log_group, trace_sampling, scrape_target,
	// rule, metric_route, log_route, trace_route, log_signal, trace_signal, and
	// unsupported. Cardinality is bounded by that closed set so an operator can
	// answer "which observability signal class is losing coverage?" at 3 AM.
	MetricDimensionCoverageSignal = "coverage_signal"
	// MetricDimensionResolutionMode labels the observability coverage COVERS edge
	// projection counter (eshu_dp_observability_coverage_edges_total) with the
	// closed enum of target resolution modes the coverage index uses: arn,
	// bare_id, or correlation_anchor. It lets an operator answer "which identity
	// path proved the covered edges, and is exact coverage shrinking?" at 3 AM.
	MetricDimensionResolutionMode = "resolution_mode"
	// MetricDimensionEndpointKind labels the security-group endpoint node
	// materialization counter (eshu_dp_security_group_endpoint_nodes_total) with
	// the closed enum of network-reachability endpoint node kinds the reducer
	// materializes: cidr_block or prefix_list. Cardinality is bounded by that
	// closed set so an operator can answer "are CIDR or prefix-list endpoint nodes
	// landing, and did a generation produce zero?" at 3 AM.
	MetricDimensionEndpointKind = "endpoint_kind"
	// MetricDimensionPrincipalKind labels the IAM CAN_ASSUME edge projection
	// counter (eshu_dp_iam_can_assume_edges_total) with the closed enum of
	// resolved assuming-principal node kinds: role or user. Cardinality is
	// bounded by that closed set so an operator can answer "are role- or
	// user-assumed trust edges landing, and did a generation produce zero?" at
	// 3 AM.
	MetricDimensionPrincipalKind = "principal_kind"
	// MetricDimensionCloudFormationSection labels
	// CloudFormationPositionFallbacks (issue #5328) with the closed
	// CloudFormation section name the fallback occurred in: Parameters,
	// Conditions, Resources, or Outputs. Never a raw entity or export name.
	MetricDimensionCloudFormationSection = "cloudformation_section"
)

const (
	// MetricDimensionRead labels eshu_dp_status_snapshot_read_duration_seconds
	// with the status snapshot reader that ran. The value set is closed: one
	// constant per reader in postgres.StatusStore.ReadStatusSnapshotFiltered
	// (scope_counts, active_work_summary, coordinator, and so on).
	// It also labels the eshu_dp_package_manifest_dependency_read_* histograms
	// with the query text a manifest dependency read ran: plain or
	// maven_family (#9586). It labels
	// eshu_dp_crossplane_redrive_targets_enqueued_total and
	// eshu_dp_crossplane_redrive_pages_processed_total with the redrive
	// discovery leg: active or delta_base (#10094).
	MetricDimensionRead = "read"

	// MetricDimensionCaller labels eshu_dp_terraform_backend_canonical_read_duration_seconds
	// with the service that ran the read. The value set is closed: one
	// constant per production wiring site (api, workflow-coordinator,
	// reducer, ingester, bootstrap-index, projector) plus unknown for reads
	// whose caller was not threaded through (#10102). Raw caller strings
	// must never reach the wire: the tfstate sensor normalizes anything
	// outside the closed set to unknown.
	MetricDimensionCaller = "caller"

	// MetricDimensionGauge labels the eshu_dp_gauge_snapshot_* metrics with the
	// observable gauge (or gauge family) whose graph-backed values a background
	// snapshot refresher serves to /metrics scrapes (#7062). The value set is
	// closed: one constant per registered refresher source in
	// go/cmd/reducer (edges_by_source_tool, files_by_language,
	// graph_orphan_nodes).
	MetricDimensionGauge = "gauge"

	// MetricDimensionProperty labels
	// eshu_dp_graph_oversized_index_keys_skipped_total with the indexed
	// graph property whose value was too large. The value set is closed: the
	// properties the Go-owned graph schema indexes (#7058).
	MetricDimensionProperty = "property"

	// MetricDimensionTable labels the six unscoped content-search instruments
	// (eshu_dp_content_search_unscoped_total and its duration, overrun,
	// tail-cancel, step-cancel and no-progress siblings) with the table the
	// budgeted walk searched. For those six instruments the value set is
	// closed: content_files for the file route and content_entities for the
	// entity route (#7009). The key is shared: the generation-retention
	// rows-pruned counter (eshu_dp_generation_retention_rows_pruned_total)
	// also carries "table", with its own bounded retention table names, so a
	// consumer must not read the two-value set off the key alone.
	MetricDimensionTable = "table"
)
