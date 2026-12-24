// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package graph

import "slices"

// This file is the read-side projection of core's schema constraint
// label sets (go/internal/graph/schema_tables.go and
// schema_id_constraint.go at the recorded port SHA). Core derives the
// id set from its DDL strings and lists the uid set literally; the SDK
// leaf carries the resulting label sets only, never the DDL itself.
// AC3 re-points core's derivation tests at this projection.

// uidConstraintLabels is copied byte-for-byte from core schema_tables.go.
var uidConstraintLabels = []string{
	// AlertRule backs the uid MERGE for Grafana/Mimir alert rules (#12236).
	"AlertRule",
	"AnalyticsModel",
	"Annotation",
	"ArgoCDApplication",
	"ArgoCDApplicationSet",
	"AtlantisProject",
	"AtlantisWorkflow",
	"CidrBlock",
	"Class",
	"CloudResource",
	// CloudSecurityFinding backs the uid uniqueness constraint on normalized
	// cloud security, posture, vulnerability, and health finding nodes (#12405).
	"CloudSecurityFinding",
	// CloudFormation extended entities (#5954). Registered here rather than as
	// composite (name, path, line_number) constraints in schemaConstraints: the
	// projector MERGEs these by uid, and schemaConstraints entries pass through
	// dialect.constraint(), which drops composite constraints for NornicDB --
	// the DEFAULT backend. A composite entry would leave these labels with no
	// uniqueness constraint exactly where it matters most.
	"CloudFormationCondition",
	"CloudFormationExport",
	"CloudFormationImport",
	"CloudFormationOutput",
	"CloudFormationParameter",
	"CloudFormationResource",
	"CodeTaintEvidence",
	"ContainerImage",
	"ContainerImageDescriptor",
	"ContainerImageIndex",
	"ContainerImageTagObservation",
	"CrossplaneClaim",
	"CrossplaneComposition",
	"CrossplaneXRD",
	"DashboardAsset",
	"DNSRecord",
	"DockerfileInstall",
	"DataAsset",
	"DataColumn",
	"DataContract",
	"DataOwner",
	"DataQualityCheck",
	// DocumentationDocument and DocumentationSection back the uid MERGE in
	// canonical/node/documentation_edges.go (#12263). DocumentationSection
	// carried only the Neo4j-only #7057 documentation_section_uid RANGE index
	// before; the uniqueness constraint replaces it on Neo4j and gives
	// NornicDB a seek for the same MERGE.
	"DocumentationDocument",
	"DocumentationSection",
	"Enum",
	// EscalationPolicy backs the uid MERGE for live PagerDuty escalation
	// policies (#12236 observability/PagerDuty topology).
	"EscalationPolicy",
	"ExternalPrincipal",
	"File",
	"FluxBucket",
	"FluxGitRepository",
	"FluxHelmRelease",
	"FluxHelmRepository",
	"FluxKustomization",
	"FluxOCIRepository",
	"Function",
	"GitlabJob",
	"GitlabPipeline",
	// GrafanaDashboard backs the uid MERGE for live Grafana dashboards (#12236).
	"GrafanaDashboard",
	"HelmChart",
	"HelmValues",
	"HelmValueDefinition",
	"HelmTemplateValueUsage",
	// IAMWildcardScope backs the uid uniqueness constraint on broad/wildcard IAM
	// permission scope nodes (#12305).
	"IAMWildcardScope",
	"ImplBlock",
	// Incident backs the uid MERGE for provider incident records (#12236).
	"Incident",
	"IncidentRoutingEvidence",
	"Interface",
	"K8sResource",
	// KubernetesNamespace backs the uid MERGE in
	// kubernetes/namespace.go (issue #5651): before this constraint
	// existed, MERGE (n:KubernetesNamespace {uid: row.uid}) fell back to an
	// unindexed KubernetesNamespace label scan on every reducer write. See the
	// kubernetes_namespace_cluster_id / kubernetes_namespace_namespace read
	// indexes in schema_tables_indexes.go for the sibling read-path fix.
	"KubernetesNamespace",
	// The #12231 live topology labels back the kubernetes/topology writer's
	// uid MERGE and its MATCH-MATCH-MERGE edge endpoints.
	"KubernetesExternalSecret",
	"KubernetesGatewayRoute",
	"KubernetesGitOpsApplication",
	"KubernetesIngress",
	"KubernetesNode",
	"KubernetesPVC",
	"KubernetesSecret",
	"KubernetesService",
	"KubernetesWorkload",
	"KustomizeOverlay",
	// LokiLogStream backs the uid MERGE for live Loki log streams (#12236).
	"LokiLogStream",
	"Macro",
	"Module",
	// ObservabilitySource backs the uid MERGE for Grafana datasources and
	// other observability source instances (#12236).
	"ObservabilitySource",
	// OnCallSchedule backs the uid MERGE for PagerDuty schedules (#12236).
	"OnCallSchedule",
	"PagerDutyDeclaration",
	// PagerDutyService backs the uid MERGE for live PagerDuty services (#12236).
	"PagerDutyService",
	"Package",
	"PackageArtifact",
	"PackageDependency",
	"PackageRegistryPackageArtifact",
	"PackageRegistryPackageDependency",
	"PackageRegistryPackage",
	"PackageRegistryPackageVersion",
	"PackageRegistryRegistryEvent",
	"PackageVersion",
	"PrefixList",
	"Property",
	"Protocol",
	"ProtocolImplementation",
	"QueryExecution",
	"Record",
	// RegistryEvent/PackageRegistryRegistryEvent back one source-reported
	// package_registry.registry_event fact (#5458): a publish/yank/unyank/
	// deprecate/delete/unlist lifecycle record scoped to a PackageVersion, the
	// per-version timeline the epic names.
	"RegistryEvent",
	// ResourceVulnerabilityPosture backs the uid uniqueness constraint on
	// per-resource vulnerability scan posture nodes (#12455).
	"ResourceVulnerabilityPosture",
	// SSM host inventory observation labels (eshu-hq/eshu#9558): MERGEd by
	// stable uid, so each backend seeks the uid constraint below instead of
	// scanning the label per row.
	"SSMHostApplication",
	"SSMHostPlatform",
	"SecretsIAMSecretMetadataPath",
	"SecretsIAMServiceAccount",
	"SecretsIAMVaultAuthRole",
	"SecretsIAMVaultPolicy",
	"SecurityGroupRule",
	"ShellCommand",
	"SqlColumn",
	"SqlFunction",
	"SqlIndex",
	"SqlMigration",
	"SqlTable",
	"SqlTrigger",
	"SqlView",
	"Struct",
	"TerraformDataSource",
	"TerraformBackend",
	"TerraformCheck",
	"TerraformImport",
	"TerraformLockProvider",
	"TerraformLocal",
	"TerraformModule",
	"TerraformMovedBlock",
	"TerraformOutput",
	"TerraformProvider",
	"TerraformRemovedBlock",
	"TerraformResource",
	// TerraformStateResource is the state-side sibling of TerraformResource
	// (#5443). Before this split, both config-declared and Terraform-state-
	// observed resources shared the TerraformResource label; the state-side
	// canonical writer (tfstate_canonical_writer.go) now MERGEs its own label
	// so config-declared and state-applied resources are distinguishable by
	// label alone, with zero heuristics. Only a uid uniqueness constraint is
	// registered here (see schema_tables.go's Terraform entity constraints
	// comment for why the composite (name, path, line_number) shape does not
	// carry over: state rows use a synthetic tfstate:// path and a hardcoded
	// line_number of 1, so uid — already a collision-resistant sha256 over
	// kind/scope/lineage/address — is state resources' only meaningful
	// identity key).
	// TempoService backs the uid MERGE for traced runtime services (#12236).
	"TempoService",
	"TerraformBlock",
	"TerraformStateResource",
	"TerraformVariable",
	"TerragruntConfig",
	// TrustedAdvisorCheck backs the uid uniqueness constraint on deduplicated
	// Trusted Advisor check/recommendation nodes (#12455).
	"TrustedAdvisorCheck",
	"TerragruntDependency",
	"TerragruntInput",
	"TerragruntLocal",
	// ToxicCombinationFinding backs the uid uniqueness constraint on Phase 3
	// compound host risk finding nodes (#12306).
	"ToxicCombinationFinding",
	"TypeAlias",
	"TypeAnnotation",
	"Typedef",
	"Trait",
	"Union",
	"Variable",
	// WorkItem backs the uid MERGE for Jira work items projected from winning
	// work_items_current rows (#12263, storage/cypher/edge/writer/workitem).
	"WorkItem",
	"Component",
	"OciImageDescriptor",
	"OciImageIndex",
	"OciImageManifest",
	"OciImageReferrer",
	"OciImageTagObservation",
	"OciRegistryRepository",
}

// idConstraintLabels holds every label core's schemaConstraints gives a
// single-property id uniqueness constraint, in sorted order.
var idConstraintLabels = []string{
	"AdvisoryGroup",
	"Attestation",
	"CIDeployment",
	"CIRun",
	"CloudAction",
	"Endpoint",
	"EvidenceArtifact",
	"Platform",
	"Repository",
	"SBOMDocument",
	"SecurityAlert",
	"Workload",
	"WorkloadInstance",
}

var uidConstrainedLabelSet = func() map[string]struct{} {
	set := make(map[string]struct{}, len(uidConstraintLabels))
	for _, label := range uidConstraintLabels {
		set[label] = struct{}{}
	}
	return set
}()

var idConstrainedLabelSet = func() map[string]struct{} {
	set := make(map[string]struct{}, len(idConstraintLabels))
	for _, label := range idConstraintLabels {
		set[label] = struct{}{}
	}
	return set
}()

// HasUIDUniquenessConstraint reports whether the graph schema gives label a
// <label>_uid_unique uniqueness constraint. The label match is exact and
// case-sensitive.
func HasUIDUniquenessConstraint(label string) bool {
	_, ok := uidConstrainedLabelSet[label]
	return ok
}

// UIDUniquenessConstrainedLabels returns every label
// HasUIDUniquenessConstraint reports true for, sorted, as a fresh slice.
func UIDUniquenessConstrainedLabels() []string {
	return sortedLabels(uidConstrainedLabelSet)
}

// HasIDUniquenessConstraint reports whether the graph schema gives label
// an id uniqueness constraint. The label match is exact and case-sensitive.
func HasIDUniquenessConstraint(label string) bool {
	_, ok := idConstrainedLabelSet[label]
	return ok
}

// IDUniquenessConstrainedLabels returns every label
// HasIDUniquenessConstraint reports true for, sorted, as a fresh slice.
func IDUniquenessConstrainedLabels() []string {
	return sortedLabels(idConstrainedLabelSet)
}

// sortedLabels returns the keys of set in ascending order.
func sortedLabels(set map[string]struct{}) []string {
	labels := make([]string, 0, len(set))
	for label := range set {
		labels = append(labels, label)
	}
	slices.Sort(labels)
	return labels
}
