// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package telemetrycontract

// (continued)
const (
	SpanEvidenceDiscovery                 = "ingestion.evidence_discovery"
	SpanIaCReachabilityMaterialization    = "iac_reachability.materialize"
	SpanSQLRelationshipMaterialization    = "reducer.sql_relationship_materialization"
	SpanInheritanceMaterialization        = "reducer.inheritance_materialization"
	SpanCrossRepoResolution               = "reducer.cross_repo_resolution"
	SpanCodeImportRepoEdge                = "reducer.code_import_repo_edge"
	SpanSharedAcceptanceLookup            = "shared_acceptance.lookup"
	SpanSharedAcceptanceUpsert            = "shared_acceptance.upsert"
	SpanQueryRelationshipEvidence         = "query.relationship_evidence"
	SpanQueryEvidenceCitationPacket       = "query.evidence_citation_packet"
	SpanQueryDocumentationFindings        = "query.documentation_findings"
	SpanQueryDocumentationFacts           = "query.documentation_facts"
	SpanQueryDocumentationEvidencePacket  = "query.documentation_evidence_packet"
	SpanQueryDocumentationPacketFreshness = "query.documentation_packet_freshness"
	// SpanQuerySemanticEvidence wraps opt-in semantic documentation observation
	// and code-hint fact reads. It is separate from deterministic documentation,
	// code, and graph-truth routes so API/MCP callers can distinguish semantic
	// provenance from canonical truth in traces.
	SpanQuerySemanticEvidence = "query.semantic_evidence"
	// SpanQuerySemanticSearch wraps bounded curated search-document retrieval
	// exposed through the HTTP API and MCP transport.
	SpanQuerySemanticSearch = "query.semantic_search"
	// SpanQuerySemanticSearchPersistedIndex times the persisted BM25 lookup,
	// including row iteration and document decoding.
	SpanQuerySemanticSearchPersistedIndex = "query.semantic_search.persisted_index"
	// SpanQuerySemanticSearchVectorReady times the optional freshness probe.
	SpanQuerySemanticSearchVectorReady = "query.semantic_search.vector_ready"
	// SpanQueryDocumentationAggregate wraps cheap-summary count and inventory
	// aggregates over reducer-owned documentation findings. Replaces the
	// page-and-iterate caller pattern for ecosystem-level questions like
	// "how many findings per status?".
	SpanQueryDocumentationAggregate   = "query.documentation_aggregate"
	SpanQueryDeadIaC                  = "query.dead_iac"
	SpanQueryIaCUnmanagedResources    = "query.iac_unmanaged_resources"
	SpanQueryIaCManagementStatus      = "query.iac_management_status"
	SpanQueryIaCManagementExplanation = "query.iac_management_explanation"
	SpanQueryIaCTerraformImportPlan   = "query.iac_terraform_import_plan"
	SpanQueryAWSRuntimeDriftFindings  = "query.aws_runtime_drift_findings"
	// SpanQueryTerraformConfigStateDriftFindings wraps the bounded active
	// Terraform config-vs-state drift finding read
	// (POST /api/v0/terraform/config-state-drift/findings, issue #5442). The
	// span carries only stable route and capability attributes; state-snapshot
	// scope, resource address, and evidence identifiers remain in the
	// authorized response and out of telemetry.
	SpanQueryTerraformConfigStateDriftFindings = "query.terraform_config_state_drift_findings"
	// SpanQueryReplatformingSelectors wraps the bounded active AWS collector
	// scope inventory read (GET /api/v0/replatforming/selectors). The span carries
	// only stable route and capability attributes; account, region, service, and
	// scope identifiers remain in the authorized response and out of telemetry.
	SpanQueryReplatformingSelectors = "query.replatforming_selectors"
	// SpanQueryReplatformingRollups wraps the bounded replatforming drift and
	// readiness rollup read (POST /api/v0/replatforming/rollups). It aggregates
	// active AWS runtime drift and IaC findings by account, environment, and
	// service over the provider-neutral source-state taxonomy. The span carries
	// only the stable http.route and eshu.capability attributes; per-resource
	// identities stay out of span and metric labels.
	SpanQueryReplatformingRollups = "query.replatforming_rollups"
	// SpanQueryReplatformingPosture wraps the aggregated IaC coverage and
	// migration-readiness read (GET /api/v0/replatforming/posture). Besides
	// route and capability it carries only replatforming.target_cloud, the
	// bounded group count, and the truncation flag; account and resource
	// identities stay in the authorized response.
	SpanQueryReplatformingPosture = "query.replatforming_posture"
	// SpanQueryReplatformingRogueResources wraps the bounded unmanaged
	// CloudResource page (GET /api/v0/replatforming/rogue-resources). Besides
	// route and capability it carries only target_cloud, the matching total,
	// and the truncation flag.
	SpanQueryReplatformingRogueResources = "query.replatforming_rogue_resources"
	// SpanQueryReplatformingPlan wraps the service-scoped replatforming plan
	// composition (POST /api/v0/replatforming/plans). It composes a
	// provider-neutral ReplatformingPlan over reducer-owned IaC management and
	// runtime-drift evidence and carries the stable http.route and
	// eshu.capability attributes so the plan compose read is distinguishable from
	// the underlying unmanaged-resource and import-plan reads.
	SpanQueryReplatformingPlan = "query.replatforming_plan"
	// SpanQueryReplatformingOwnership wraps the bounded unmanaged-resource
	// ownership packet read (POST /api/v0/replatforming/ownership-packets). It
	// composes owner, repository, module, service, and environment candidates for
	// active AWS drift findings from reducer-owned fields. The span carries only
	// the stable http.route and eshu.capability attributes; per-resource
	// identities and candidate values stay out of span and metric labels.
	SpanQueryReplatformingOwnership = "query.replatforming_ownership"
	// SpanQueryIaCResources wraps the bounded Terraform/IaC resource list read
	// over the authoritative graph (GET /api/v0/iac/resources). It carries the
	// stable http.route and eshu.capability attributes so the IaC inventory
	// browse read is distinguishable from dead-IaC and management reads.
	SpanQueryIaCResources        = "query.iac_resources"
	SpanQueryInfraResourceSearch = "query.infra_resource_search"
	// SpanQueryInfraRelationships wraps the bounded per-entity relationship read
	// over the authoritative graph (POST /api/v0/infra/relationships, the MCP
	// analyze_infra_relationships tool). It carries the stable http.route and
	// eshu.capability attributes plus the resolved relationship_filter so an
	// operator can confirm whether a relationship_type argument narrowed the read.
	SpanQueryInfraRelationships = "query.infra_relationships"
	// SpanQueryInfraResourceAggregate wraps cheap-summary count and inventory
	// aggregates over the authoritative infrastructure graph. Replaces the
	// page-and-iterate caller pattern for ecosystem-level questions like
	// "how many resources per provider?".
	SpanQueryInfraResourceAggregate = "query.infra_resource_aggregate"
	// SpanQueryEcosystemDependencyGraph wraps the bounded single-call
	// ecosystem dependency graph read (GET
	// /api/v0/ecosystem/dependency-graph). It carries only the stable
	// http.route and eshu.capability attributes; repository identities and
	// match patterns stay out of span and metric labels.
	SpanQueryEcosystemDependencyGraph = "query.ecosystem_dependency_graph"
	// SpanQueryContainerImageList wraps the bounded container-image (OCI) list
	// read over the authoritative (:ContainerImage) graph that backs the
	// console Images browse surface.
	SpanQueryContainerImageList = "query.container_image_list"
	// SpanQueryContainerImageTagHistory wraps the bounded, ordered read of one
	// image_ref's captured ContainerImageTagObservation history (issue #5459):
	// what digest a tag was first observed as, and the order its digests
	// changed.
	SpanQueryContainerImageTagHistory = "query.container_image_tag_history"
	// SpanQueryCloudResourceList wraps the bounded keyset-paged list of cloud
	// provider resources (CloudResource nodes) served by GET
	// /api/v0/cloud/resources. Distinct from the aggregate span so operators can
	// separate per-row inventory browsing from rollup counts.
	SpanQueryCloudResourceList = "query.cloud_resource_list"
	// SpanQuerySSMHostInventoryReadback wraps the bounded, paged readback of
	// admitted SSM host inventory observations with their read-time capture
	// status served by GET /api/v0/cloud/ssm-host-inventory. The span carries
	// only the stable http.route and eshu.capability attributes; host
	// identities, capture times, and application row contents stay out of span
	// and metric labels.
	SpanQuerySSMHostInventoryReadback = "query.ssm_host_inventory_readback"
	SpanQuerySSMHostInventorySummary  = "query.ssm_host_inventory_summary"
	// SpanQueryCloudDNSRecords wraps the bounded, keyset-paged active-generation
	// multi-cloud DNS record readback served by GET /api/v0/cloud/dns-records
	// and list_dns_records (#12224).
	SpanQueryCloudDNSRecords = "query.cloud_dns_records"
	// SpanQueryCloudInventoryReadback wraps the bounded, paginated readback of
	// canonical multi-cloud resource identities (reducer_cloud_resource_identity
	// rows) served by GET /api/v0/cloud/inventory. It is distinct from the
	// graph-backed cloud_resource_list span because this read resolves
	// reducer-owned canonical identity facts from Postgres rather than the
	// CloudResource graph projection. The span carries only the stable http.route
	// and eshu.capability attributes; cloud_resource_uid, raw identities,
	// account/project/subscription scopes, and provider locators stay out of span
	// and metric labels.
	SpanQueryCloudInventoryReadback = "query.cloud_inventory_readback"
	// SpanQueryCloudRuntimeDriftFindings wraps the bounded, paginated readback of
	// provider-neutral runtime drift findings (reducer_multi_cloud_runtime_drift_finding
	// rows) served by POST /api/v0/cloud/runtime-drift/findings. It is distinct
	// from the AWS-specific aws_runtime_drift_findings span because this read
	// resolves the provider-neutral drift fact keyed on canonical
	// cloud_resource_uid so AWS, GCP, and Azure findings share one surface. The
	// span carries only the stable http.route and eshu.capability attributes;
	// cloud_resource_uid, raw identities, scope ids, and provider locators stay
	// out of span and metric labels.
	SpanQueryCloudRuntimeDriftFindings        = "query.cloud_runtime_drift_findings"
	SpanQueryCodeStructuralInventory          = "query.code_structural_inventory"
	SpanQueryCodeDivergence                   = "query.code_divergence_findings"
	SpanQueryCodeTopicInvestigation           = "query.code_topic_investigation"
	SpanQueryDeadCodeInvestigation            = "query.dead_code_investigation"
	SpanQueryChangeSurfaceInvestigation       = "query.change_surface_investigation"
	SpanQueryEntityMap                        = "query.entity_map"
	SpanQueryResourceInvestigation            = "query.resource_investigation"
	SpanQueryPackageRegistryPackages          = "query.package_registry_packages"
	SpanQueryPackageRegistryVersions          = "query.package_registry_versions"
	SpanQueryPackageRegistryDependencies      = "query.package_registry_dependencies"
	SpanQueryDependencies                     = "query.dependencies"
	SpanQueryManifestDependencies             = "query.manifest_dependencies"
	SpanQueryCodeownersOwnership              = "query.codeowners_ownership"
	SpanQueryOwnershipResolve                 = "query.ownership_resolve"
	SpanQueryRuntimeDeclarations              = "query.runtime_declarations"
	SpanQueryTerraformProviders               = "query.terraform.providers"
	SpanQueryTerraformModules                 = "query.terraform.modules"
	SpanQueryDeploymentConfig                 = "query.deployment_config"
	SpanQueryRepositoryDeployedInfrastructure = "query.repository_deployed_infrastructure"
	SpanQueryRepositoryWorkingContext         = "query.repository_working_context"
	SpanQueryToxicCombinations                = "query.toxic_combinations"
	SpanQuerySecurityFindings                 = "query.security_findings"
	SpanQuerySecurityFindingsSummary          = "query.security_findings_summary"
	SpanQuerySecurityFindingsCoverage         = "query.security_findings_coverage"
	SpanQuerySecurityCVECorrelation           = "query.security_cve_correlation"
	SpanQuerySecurityPosture                  = "query.security_posture"
	SpanQuerySecurityRemediationTopActions    = "query.security_remediation_top_actions"
	SpanQuerySecurityRemediationResources     = "query.security_remediation_resources"
	SpanQuerySecurityGroups                   = "query.security_groups"
	SpanQuerySecurityEdgeCloudflare           = "query.security_edge_cloudflare"
	SpanQuerySecurityComputePostureList       = "query.security_compute_posture_list"
	SpanQuerySecurityComputePostureSummary    = "query.security_compute_posture_summary"
	SpanQuerySecurityRemediationProgress      = "query.security_remediation_progress"
	SpanQuerySecurityTrustedAdvisorChecks     = "query.security_trusted_advisor_checks"
	SpanQuerySecurityTrustedAdvisorSummary    = "query.security_trusted_advisor_summary"
	SpanQuerySecurityTrustedAdvisorResources  = "query.security_trusted_advisor_resources"
	SpanQueryHostBlastRadius                  = "query.host_blast_radius"
	SpanTerraformStateClaimProcess            = "tfstate.collector.claim.process"
	SpanTerraformStateDiscoveryResolve        = "tfstate.discovery.resolve"
	SpanTerraformStateSourceOpen              = "tfstate.source.open"
	SpanTerraformStateParserStream            = "tfstate.parser.stream"
	SpanTerraformStateFactEmitBatch           = "tfstate.fact.emit_batch"
	SpanTerraformStateCoordinatorDone         = "tfstate.coordinator.complete"
	SpanWebhookHandle                         = "webhook.handle"
	SpanWebhookStore                          = "webhook.store"
	SpanOCIRegistryScan                       = "oci_registry.scan"
	SpanOCIRegistryAPICall                    = "oci_registry.api_call"
	SpanKubernetesLiveSnapshot                = "kubernetes_live.snapshot"
	SpanKubernetesLiveAPICall                 = "kubernetes_live.api_call"
	SpanVaultLiveSnapshot                     = "vault_live.snapshot"
	SpanPackageRegistryObserve                = "package_registry.observe"
	SpanPackageRegistryFetch                  = "package_registry.fetch"
	SpanAWSCollectorClaimProcess              = "aws.collector.claim.process"
	SpanAWSCredentialsAssumeRole              = "aws.credentials.assume_role"
	SpanAWSServiceScan                        = "aws.service.scan"
	SpanAWSServicePaginationPage              = "aws.service.pagination.page"
	// SpanReducerValueFlowInputsFence wraps the #6923 value-flow refresh
	// singleton's input-liveness fence read: one statement checking whether
	// every active-generation writer of the cloud-sink chain
	// (code_function_summary, code_call_materialization,
	// workload_materialization, workload_cloud_relationship_materialization,
	// iam_can_perform_materialization, aws_resource_materialization) and the
	// runs_in/invokes_cloud_action shared-projection intents have drained,
	// run before the fixpoint solve so a refusal costs one index probe and no
	// graph read. The span carries the fence outcome so a trace shows
	// whether the singleton deferred, was abandoned past the bound,
	// proceeded straight to the solve, or hit a fence read error.
	SpanReducerValueFlowInputsFence = "reducer.value_flow_inputs_fence"
)

// (continued)
const (
	// SpanQueryResourceToCodeTraversal wraps the trace-resource-to-code
	// graph traversal stage (#7931 option C, observability only): the
	// resolved-anchor traversal build plus the bounded graph run, through
	// Go-side page shaping. It carries the closed stage-timing attribute
	// set (start label, max depth, limit, scoped, rows expanded vs rows
	// returned, max depth reached, traversal milliseconds) so an operator
	// can tell a slow traversal from slow shaping without changing the
	// traversal statement or the response.
	SpanQueryResourceToCodeTraversal = "query.resource_to_code.traversal"

	// SpanQueryReadCache wraps one query read-cache middleware lookup and
	// optional singleflight backend fetch (#12490). Attributes carry only
	// bounded route family and outcome tokens, never credentials, tenants,
	// or cache keys.
	SpanQueryReadCache = "query.read_cache"

	// Dependency service spans — track external call performance.
	SpanPostgresExec  = "postgres.exec"
	SpanPostgresQuery = "postgres.query"
	SpanNeo4jExecute  = "neo4j.execute"
)
