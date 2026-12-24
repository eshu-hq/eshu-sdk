// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package telemetrycontract

// Span names define the stable data-plane tracing contract.
const (
	SpanCollectorObserve     = "collector.observe"
	SpanCollectorStream      = "collector.stream"
	SpanScopeAssign          = "scope.assign"
	SpanFactEmit             = "fact.emit"
	SpanProjectorRun         = "projector.run"
	SpanReducerIntentEnqueue = "reducer_intent.enqueue"
	SpanReducerRun           = "reducer.run"
	SpanReducerBatchClaim    = "reducer.batch_claim"
	// SpanSupplyChainImpactFanOut wraps one supply-chain impact pass's holder
	// fan-out (#9695): the holder read and the reopen statements. Attributes
	// carry the source scope, generation, holder count, and outcome counts.
	SpanSupplyChainImpactFanOut = "supply_chain_impact.fanout"
	// SpanSupplyChainImpactSuppressionDiff wraps one supply-chain impact
	// pass's suppression diff (#10019): the candidate read and the walk,
	// inside the writer transaction. The handler opens it around the write
	// when the pass's generation carries suppressions; attributes carry the
	// action, baseline kind, row and id counts, and the diff duration.
	SpanSupplyChainImpactSuppressionDiff = "supply_chain_impact.suppression_diff"
	// SpanSupplyChainImpactWinnersResweep wraps one supply-chain impact winners
	// resweep (#9774): the lease-held transaction that reconciles the winners
	// read model. Attributes carry the inserted, updated, deleted and unchanged
	// row counts, or skipped when another resweep was in flight.
	SpanSupplyChainImpactWinnersResweep = "supply_chain_impact.winners_resweep"
	// SpanMediaTranscriptEngineRun wraps one out-of-process local
	// speech-to-text engine run behind the document/media Engine contract
	// (#9729). Attributes carry the engine name, closed outcome, input bytes,
	// audio duration, and segment counts; never transcript text or paths.
	SpanMediaTranscriptEngineRun = "media.transcript_engine.run"
	// SpanMediaTranscriptExtract wraps one media transcript extraction: media
	// preflight, the engine call, and redaction into documentation facts
	// (#9729, caller lane #8879). Attributes carry only bounded values
	// (status, input bytes, segment and redaction counts), never transcript
	// text.
	SpanMediaTranscriptExtract = "media.transcript_extract"
	// SpanReducerChangedSinceLink wraps one changed-since link transaction
	// (#7127 PR-3a): one activation of one scope linked, broken or retried.
	SpanReducerChangedSinceLink = "reducer.changed_since_link"
	// SpanReducerActivationObligationSettle wraps one activation obligation
	// settle (#7584): finalize, the maintenance callback when the phase is
	// missing, and the second finalize, with scope_id, generation_id,
	// claim_token, outcome and any hold or failure reason as attributes.
	SpanReducerActivationObligationSettle = "reducer.activation_obligation_settle"
	// SpanReducerProducerActivationSettle wraps one producer activation
	// settle (#7635): claim age, the dependency-index reopen and the
	// token-fenced completion, with scope_id, generation_id, claim_token,
	// outcome and any failure reason as attributes.
	SpanReducerProducerActivationSettle = "reducer.producer_activation_settle"
	// SpanReducerEshuSearchIndexWrite wraps the reducer-owned persisted search
	// index write path for curated EshuSearchDocument projection. It covers
	// document/term retire, document/term upsert, and stats refresh work so a
	// trace can distinguish index refresh latency from the broader reducer run.
	SpanReducerEshuSearchIndexWrite = "reducer.eshu_search_index_write"
	// SpanReducerDriftEvidenceLoad wraps the PostgresDriftEvidenceLoader call
	// for one config_state_drift intent. Children spans on the InstrumentedDB
	// surface each component query (config-side terraform_resources, active
	// state-snapshot lookup, current and optional prior state-resources, and
	// the prior-config-addresses walk that activates removed_from_config).
	// Operators reading a trace can tell which of those is slow without
	// instrumenting each call site individually.
	SpanReducerDriftEvidenceLoad = "reducer.drift_evidence_load"
	// SpanReducerAWSRuntimeDriftEvidenceLoad wraps the Postgres AWS runtime
	// drift loader. Child Postgres query spans expose the AWS-resource scan,
	// bounded active-state ARN join, and config-owner lookup per state scope.
	SpanReducerAWSRuntimeDriftEvidenceLoad = "reducer.aws_runtime_drift_evidence_load"
	// SpanReducerCodeDriftedEvidenceLoad wraps the Postgres code-drifted
	// loader. Child Postgres query spans expose the band self-join
	// nomination, the member row lookup, and the exclusion counters per
	// repo scope.
	SpanReducerCodeDriftedEvidenceLoad = "reducer.code_drifted_evidence_load"
	// SpanReducerMultiCloudRuntimeDriftEvidenceLoad wraps the Postgres
	// multi-cloud runtime drift loader (issues #1997, #1998). Child Postgres
	// query spans expose the observed provider-inventory scan, the bounded
	// active-state identity join, and the config-owner lookup per state scope so
	// a trace shows which sub-scan is slow without instrumenting each call site.
	SpanReducerMultiCloudRuntimeDriftEvidenceLoad = "reducer.multi_cloud_runtime_drift_evidence_load"
	// SpanReducerAWSRelationshipMaterialization wraps the AWS relationship edge
	// projection (issue #805): fact load, in-memory join-index build, target
	// resolution across the three join modes, and the batched MATCH-MATCH-MERGE
	// edge write. The span carries materialized vs unresolved edge counts so a
	// trace shows whether forward-looking targets degraded gracefully.
	SpanReducerAWSRelationshipMaterialization = "reducer.aws_relationship_materialization"
	// SpanReducerAWSCloudImageMaterialization wraps the AWS cloud-image edge
	// projection (issue #5450): fact load, source CloudResource join-index
	// build, resolved_image_uri digest-ref parsing, and the batched
	// MATCH-MATCH-MERGE CloudResource -> ContainerImage edge write. The span
	// carries materialized vs skipped edge counts (by policy/resolution
	// disposition) so a trace shows whether the tag-only ECS policy skip, an
	// unresolved digest, or an unscanned source degraded gracefully without
	// fabricating an edge.
	SpanReducerAWSCloudImageMaterialization = "reducer.aws_cloud_image_materialization"
	// SpanReducerCloudResourceOwnershipCorrelation wraps derived cloud resource
	// ownership correlation (#12462): fact load, bounded workflow-image and
	// graph evidence reads, deterministic tiered ECR/Lambda correlation,
	// unconditional retract, and DERIVED_OWNED_BY edge projection.
	SpanReducerCloudResourceOwnershipCorrelation = "reducer.cloud_resource_ownership_correlation"
	// SpanReducerTerraformStateCloudMaterialization wraps the Terraform state
	// to CloudResource APPLIED_AS edge projection (#12219): fact load,
	// active-state migration-180 ARN lookup, exact-only arbitration, retract,
	// and MATCH-MATCH-MERGE edge write.
	SpanReducerTerraformStateCloudMaterialization = "reducer.terraform_state_cloud_materialization"
	// SpanReducerDNSRecordMaterialization wraps the multi-cloud DNS record
	// materialization (#12224): typed AWS/GCP/Azure DNS fact decode, active
	// sibling CloudResource join, Postgres read-model write, and :DNSRecord /
	// IN_ZONE / exact ROUTES_TO graph projection with generation-scoped retract.
	SpanReducerDNSRecordMaterialization = "reducer.dns_record_materialization"
	// SpanReducerCloudflareResourceMaterialization wraps Cloudflare resource
	// materialization (#12303): typed Cloudflare fact decode, active-generation
	// cross-cloud origin correlation, origin-bypass posture evaluation, and
	// :CloudResource / FRONTED_BY / ROUTES_TO graph projection.
	SpanReducerCloudflareResourceMaterialization = "reducer.cloudflare_resource_materialization"
	// SpanReducerCloudSecurityFindingMaterialization wraps cloud security
	// finding materialization (#12405): typed cloud_security_finding decode,
	// cross-source coalescing, verified :CloudResource AFFECTS correlation, and
	// per-source-service lifecycle retraction.
	SpanReducerCloudSecurityFindingMaterialization = "reducer.cloud_security_finding_materialization"
	// SpanReducerGCPRelationshipMaterialization wraps the GCP relationship edge
	// projection (issue #2348): fact load, in-memory join-index build keyed by
	// full resource name, support_state-aware target resolution, and the batched
	// MATCH-MATCH-MERGE GCP_<TYPE> edge write. The span carries materialized vs
	// skipped edge counts so a trace shows whether GCP relationship targets
	// degraded gracefully.
	SpanReducerGCPRelationshipMaterialization = "reducer.gcp_relationship_materialization"
	// SpanReducerObservabilityCoverageMaterialization wraps the observability
	// coverage COVERS edge projection (issue #391 PR3): fact load, classifier
	// re-run, exact-coverage edge-row extraction, and the batched
	// MATCH-MATCH-MERGE COVERS edge write. The span carries materialized vs
	// skipped edge counts so a trace shows whether derived/provenance-only
	// coverage degraded gracefully without fabricating edges.
	SpanReducerObservabilityCoverageMaterialization = "reducer.observability_coverage_materialization"
	// SpanReducerIAMCanAssumeMaterialization wraps the IAM CAN_ASSUME trust-graph
	// edge projection (issue #1134 PR2): fact load, in-memory role/user join-index
	// build, assume-principal resolution, retract, and the batched
	// MATCH-MATCH-MERGE CAN_ASSUME edge write. The span carries materialized vs
	// skipped edge counts so a trace shows whether external/service/wildcard/
	// unscanned principals degraded gracefully without fabricating edges.
	SpanReducerIAMCanAssumeMaterialization = "reducer.iam_can_assume_materialization"
	// SpanReducerKubernetesCorrelationMaterialization wraps the live-workload
	// RUNS_IMAGE edge projection (issue #388 PR3): fact load, classifier re-run plus
	// digest->uid source resolution, exact-image edge-row extraction, and the batched
	// MATCH-MATCH-MERGE RUNS_IMAGE edge write grouped by source-node label. The span
	// carries materialized vs skipped edge counts so a trace shows whether
	// provenance-only or digest-unresolvable correlation degraded gracefully without
	// fabricating or dangling edges.
	SpanReducerKubernetesCorrelationMaterialization = "reducer.kubernetes_correlation_materialization"
	// SpanReducerKubernetesTopologyMaterialization wraps the live Kubernetes
	// topology projection (#12231): fact load, node and edge row build, the
	// batched node and MATCH-MATCH-MERGE edge writes, and the scoped stale
	// retracts. It carries node, edge, and skipped-reference counts.
	SpanReducerKubernetesTopologyMaterialization = "reducer.kubernetes_topology_materialization"
	// SpanReducerCrossplaneSatisfiedByMaterialization wraps the Crossplane
	// Claim -> XRD SATISFIED_BY edge projection (issue #5347): own-scope
	// content-entity fact load, cross-scope active CrossplaneXRD fact load,
	// (group, kind) resolution against exactly one XRD, retract, and the
	// batched MATCH-MATCH-MERGE SATISFIED_BY edge write. The span carries
	// materialized vs ambiguous-skipped edge counts so a trace shows whether
	// a 2+ XRD match degraded gracefully without fabricating a representative
	// edge.
	SpanReducerCrossplaneSatisfiedByMaterialization = "reducer.crossplane_satisfied_by_materialization"
	// SpanReducerS3LogsToMaterialization wraps the S3 LOGS_TO server-access-log
	// edge projection (issue #1144 PR2): fact load, in-memory S3 bucket-name
	// join-index build, source/target bucket resolution, retract, and the batched
	// MATCH-MATCH-MERGE LOGS_TO edge write. The span carries materialized vs
	// skipped edge counts so a trace shows whether cross-account or unscanned log
	// targets degraded gracefully without fabricating edges.
	SpanReducerS3LogsToMaterialization = "reducer.s3_logs_to_materialization"
	// SpanReducerRDSPostureMaterialization wraps the RDS posture node-property
	// projection (issue #1233): fact load, the cloud_resource_uid canonical-nodes
	// readiness gate, source RDS CloudResource resolution, scoped property retract,
	// and the batched MATCH+SET posture write. It lets traces distinguish
	// source-unresolved posture facts from graph backend latency without adding
	// high-cardinality metric labels.
	SpanReducerRDSPostureMaterialization = "reducer.rds_posture_materialization"
	// SpanReducerEC2InstanceIdentityMaterialization wraps the EC2 instance
	// identity node-property projection (issue #5448): fact load, the
	// cloud_resource_uid canonical-nodes readiness gate on the EC2 instance
	// node phase (published by DomainEC2InstanceNodeMaterialization, a
	// DISTINCT entity key from the generic aws_resource node phase RDS
	// posture gates on), scoped property retract, and the batched MATCH+SET
	// ami_id write. The span makes it visible in a trace that this domain only
	// ever augments an already-materialized node and never creates one.
	SpanReducerEC2InstanceIdentityMaterialization = "reducer.ec2_instance_identity_materialization"
	// SpanReducerEC2UsesProfileMaterialization wraps the EC2 USES_PROFILE
	// instance-profile edge projection (issue #1146 PR-B): fact load, the dual-key
	// canonical-nodes readiness gate (the EC2 instance node phase plus the IAM
	// instance-profile node phase, published under different entity keys), in-memory
	// instance-profile ARN join-index build, source/target resolution, retract, and
	// the batched MATCH-MATCH-MERGE USES_PROFILE edge write. The span carries
	// materialized vs skipped edge counts so a trace shows whether cross-account or
	// unscanned profiles degraded gracefully without fabricating edges.
	SpanReducerEC2UsesProfileMaterialization = "reducer.ec2_uses_profile_materialization"
	// SpanReducerIAMInstanceProfileRoleMaterialization wraps the IAM
	// instance-profile HAS_ROLE edge projection (issue #1299): fact load, the
	// cloud_resource_uid canonical-nodes readiness gate, in-memory role ARN
	// join-index build, profile->role resolution, retract, and the batched
	// MATCH-MATCH-MERGE HAS_ROLE edge write. The span carries materialized vs
	// skipped edge counts so a trace shows whether cross-account or unscanned roles
	// degraded gracefully without fabricating edges.
	SpanReducerIAMInstanceProfileRoleMaterialization = "reducer.iam_instance_profile_role_materialization"
	// SpanReducerEC2InternetExposureMaterialization wraps EC2 internet-exposure
	// node-property projection (issue #1301): fact load, EC2 canonical-node
	// readiness, ENI/security-group/rule joins, conservative exposed/not_exposed/
	// unknown derivation, scoped retract, and the batched MATCH-only CloudResource
	// property write. The span makes missing reachability evidence visible without
	// treating absent evidence as safe.
	SpanReducerEC2InternetExposureMaterialization = "reducer.ec2_internet_exposure_materialization"
	// SpanReducerEC2BlockDeviceKMSPostureMaterialization wraps EC2 block-device
	// KMS posture node-property projection (issue #1304): fact load, the dual-key
	// canonical-nodes readiness gate (EC2 instance nodes plus EBS/KMS CloudResource
	// nodes), in-memory volume/KMS join-index build, conservative encrypted/
	// not_encrypted/mixed/unknown derivation, scoped retract, and the batched
	// MATCH-only EC2 CloudResource property write. The span makes missing volume
	// facts, missing KMS key facts, AWS-managed/default keys, and detached volumes
	// visible without treating absent evidence as safe.
	SpanReducerEC2BlockDeviceKMSPostureMaterialization = "reducer.ec2_block_device_kms_posture_materialization"
	// SpanReducerS3InternetExposureMaterialization wraps S3 internet-exposure
	// node-property projection (issue #1232): fact load, in-memory S3 bucket-name
	// source resolution, conservative exposed/not_exposed/unknown derivation,
	// scoped retract, and the batched MATCH-only CloudResource property write. The
	// span makes unknown/partial posture visible without treating absent evidence
	// as safe.
	SpanReducerS3InternetExposureMaterialization = "reducer.s3_internet_exposure_materialization"
	// SpanReducerSecurityGroupReachabilityMaterialization wraps the security-group
	// network-reachability edge projection (issue #1135 PR2b, Option D): fact load,
	// the triple canonical-nodes readiness gate, in-memory join-index build, SG
	// anchor + endpoint resolution, port-precise rule-node extraction, and the
	// batched MERGE of :SecurityGroupRule nodes plus the ALLOWS_INGRESS/EGRESS and
	// TO edges. The span carries materialized rule/edge counts and the skipped
	// tally so a trace shows whether rules degraded gracefully (unscanned SG or
	// endpoint) without fabricating or dangling edges.
	SpanReducerSecurityGroupReachabilityMaterialization = "reducer.security_group_reachability_materialization"
	// SpanReducerIAMEscalationMaterialization wraps the IAM privilege-escalation
	// CAN_ESCALATE_TO edge projection (issue #1134 PR3): fact load, the
	// cloud_resource_uid canonical-nodes readiness gate, in-memory ARN join-index
	// build, per-principal primitive evaluation against the curated escalation
	// catalog, conservative single-target resolution, and the batched MERGE of
	// CAN_ESCALATE_TO edges. The span carries materialized edge counts and the
	// skipped/deferred tally so a trace shows why escalation edges degraded
	// gracefully (wildcard/many target, Deny, condition, unscanned) without
	// fabricating or dangling edges.
	SpanReducerIAMEscalationMaterialization = "reducer.iam_escalation_materialization"
	// SpanReducerIAMCanPerformMaterialization wraps the IAM CAN_PERFORM
	// effective-permission edge projection (issue #1134 PR4a/PR4b reducer): fact load, the
	// cloud_resource_uid canonical-nodes readiness gate, in-memory ARN join-index
	// build, per-principal evaluation of the closed sensitive-action catalog against
	// the principal's trusted-Allow identity statements and exact resource-policy
	// grantees, conservative exact/single-glob single-target resolution requiring
	// the catalog-expected resource type, and the batched static-token MERGE of
	// CAN_PERFORM edges. The span carries materialized edge counts and the skipped
	// tally so a trace shows why CAN_PERFORM edges degraded gracefully
	// (uncatalogued, wildcard/many target, public or unscanned principal, Deny,
	// condition, NotAction/NotResource, self-loop) without fabricating or dangling
	// edges.
	SpanReducerIAMCanPerformMaterialization = "reducer.iam_can_perform_materialization"
	// SpanReducerValueFlowRefreshGate bounds one producer's affected-repo
	// gate read (issue #6785), carrying the producer domain, the outcome,
	// and the affected repo count.
	SpanReducerValueFlowRefreshGate = "reducer.value_flow_refresh_gate"
	// SpanReducerSecretsIAMGraphProjection wraps the secrets/IAM graph projection
	// (exact read-model rows into SecretsIAM* nodes and SECRETS_IAM_* edges).
	SpanReducerSecretsIAMGraphProjection = "reducer.secrets_iam_graph_projection"
	// SpanReducerSecretsIAMTrustChain wraps one secrets/IAM trust-chain
	// reducer intent. It carries the seed and loaded fact counts plus the
	// expansion pass count, and one duration event per phase (load, build,
	// write, follow-up), so a generation that burns its handler bound shows
	// which phase consumed it (#12614).
	SpanReducerSecretsIAMTrustChain = "reducer.secrets_iam_trust_chain"
	SpanCanonicalWrite              = "canonical.write"
	SpanCanonicalProjection         = "canonical.projection"
	SpanCanonicalRetract            = "canonical.retract"
)
