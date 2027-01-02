// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry

const (
	// IndexAPIVersion is the canonical apiVersion of a community extension index.
	IndexAPIVersion = "eshu.dev/community-extension-index/v1alpha1"
	// IndexKind is the canonical kind of a community extension index.
	IndexKind = "CommunityExtensionIndex"

	// ChannelExperimental marks an indexed package that is not trusted
	// automatically and has only basic metadata review.
	ChannelExperimental = "experimental"
	// ChannelCommunityMaintained marks a reviewed package maintained outside
	// the Eshu core project.
	ChannelCommunityMaintained = "community-maintained"
	// ChannelVerified marks a package whose metadata, proof, and provenance
	// posture passed maintainer review.
	ChannelVerified = "verified"
	// ChannelFirstParty marks a package built and released by the Eshu project.
	ChannelFirstParty = "first-party"

	// ComponentTypeCollector identifies an external collector extension entry.
	ComponentTypeCollector = "collector"
	// ComponentTypeRulePack identifies a declarative rule-pack extension entry.
	ComponentTypeRulePack = "rule-pack"
	// ComponentTypeReducer identifies the reserved Tier-3 reducer plugin type.
	ComponentTypeReducer = "reducer"

	// CorrelationDSLConformanceSchema is the required conformance schemaVersion
	// for rule-pack entries.
	CorrelationDSLConformanceSchema = "correlation-dsl"

	// PublicationStatusDraft records local readiness without external
	// marketplace publication.
	PublicationStatusDraft = "draft"
	// PublicationStatusPublished records a package with reviewed publishable
	// metadata.
	PublicationStatusPublished = "published"
	// SignatureStatusPending records missing or deferred signature proof.
	SignatureStatusPending = "pending"
	// SignatureStatusSigned records reviewed signature evidence.
	SignatureStatusSigned = "signed"
	// ProvenanceStatusPending records missing or deferred provenance proof.
	ProvenanceStatusPending = "pending"
	// ProvenanceStatusVerified records reviewed provenance evidence.
	ProvenanceStatusVerified = "verified"
	// PolicyResultMissingProof records a badge that is not installable because
	// publication proof is incomplete.
	PolicyResultMissingProof = "missing_proof"
	// PolicyResultInstallable records a badge whose reviewed policy result
	// permits installation.
	PolicyResultInstallable = "installable"
	// PolicyResultRevoked records a badge for a revoked entry that cannot be
	// installed.
	PolicyResultRevoked = "revoked"
)

// IssueCode is a stable verifier failure class.
type IssueCode string

const (
	// IssueMissingMetadata reports a required index or entry field is missing.
	IssueMissingMetadata IssueCode = "missing_metadata"
	// IssueDuplicateComponentID reports two index entries claim the same
	// component ID.
	IssueDuplicateComponentID IssueCode = "duplicate_component_id"
	// IssueDuplicateFactKind reports an entry repeats an emitted fact kind or
	// collides with another entry's emitted fact kind (distinct eshu-hq
	// first-party entries may share canonical fact kinds).
	IssueDuplicateFactKind IssueCode = "duplicate_fact_kind"
	// IssueMalformedDigest reports a digest field is present but malformed.
	IssueMalformedDigest IssueCode = "malformed_digest"
	// IssueMutableArtifactTag reports an artifact reference lacks a digest pin.
	IssueMutableArtifactTag IssueCode = "mutable_artifact_tag"
	// IssueUnsupportedChannel reports a lifecycle channel outside the v1 set
	// or a first-party channel claimed by a publisher other than eshu-hq.
	IssueUnsupportedChannel IssueCode = "unsupported_channel"
	// IssueMissingReviewLink reports an index entry without a maintainer review
	// link.
	IssueMissingReviewLink IssueCode = "missing_review_link"
	// IssueRevokedInstallable reports a revoked entry that is still marked
	// installable.
	IssueRevokedInstallable IssueCode = "revoked_installable"
	// IssueUnsupportedFactKind reports a core-owned, non-namespaced, or
	// non-canonical fact-kind claim.
	IssueUnsupportedFactKind IssueCode = "unsupported_fact_kind"
	// IssueUnsupportedSchemaVersion reports an invalid fact schema version.
	IssueUnsupportedSchemaVersion IssueCode = "unsupported_schema_version"
	// IssueUnsupportedSourceConfidence reports a source-confidence value that
	// optional components cannot emit.
	IssueUnsupportedSourceConfidence IssueCode = "unsupported_source_confidence"
	// IssueMissingConsumerContract reports an entry without a reducer/query
	// consumer contract for declared facts.
	IssueMissingConsumerContract IssueCode = "missing_consumer_contract"
	// IssueMissingProvenanceSignature reports an entry that requires provenance
	// but does not point at signature evidence.
	IssueMissingProvenanceSignature IssueCode = "missing_provenance_signature"
	// IssueMissingConformanceProof reports an entry without a conformance proof
	// artifact.
	IssueMissingConformanceProof IssueCode = "missing_conformance_proof"
	// IssueFailedConformanceProof reports a conformance proof whose status is
	// not accepted for publication metadata.
	IssueFailedConformanceProof IssueCode = "failed_conformance_proof"
	// IssueMissingCompatibilityBadge reports an entry without complete badge
	// metadata for marketplace readiness.
	IssueMissingCompatibilityBadge IssueCode = "missing_compatibility_badge"
	// IssueUnsupportedPublicationStatus reports a publication status outside
	// the v1 index vocabulary.
	IssueUnsupportedPublicationStatus IssueCode = "unsupported_publication_status"
	// IssuePlaceholderPublicationMetadata reports placeholder-only metadata on
	// an entry claiming published marketplace readiness.
	IssuePlaceholderPublicationMetadata IssueCode = "placeholder_publication_metadata"
	// IssueUnsupportedComponentType reports a componentType outside the
	// admitted discovery set.
	IssueUnsupportedComponentType IssueCode = "unsupported_component_type"
	// IssueReservedComponentType reports the reserved reducer component type.
	IssueReservedComponentType IssueCode = "reserved_component_type"
	// IssueUngrantedNamespace reports a rule-pack whose component ID sits
	// outside the publisher namespace. Index membership never grants runtime
	// trust; this check only keeps discovery metadata coherent.
	IssueUngrantedNamespace IssueCode = "ungranted_namespace"
)

// Index is the top-level static community extension index document.
type Index struct {
	APIVersion string  `yaml:"apiVersion" json:"apiVersion"`
	Kind       string  `yaml:"kind" json:"kind"`
	Entries    []Entry `yaml:"entries" json:"entries"`
}

// Entry describes one reviewed component package candidate.
type Entry struct {
	ComponentID        string             `yaml:"componentId" json:"componentId"`
	Publisher          string             `yaml:"publisher" json:"publisher"`
	Version            string             `yaml:"version" json:"version"`
	LifecycleChannel   string             `yaml:"lifecycleChannel" json:"lifecycleChannel"`
	Installable        bool               `yaml:"installable" json:"installable"`
	ManifestDigest     string             `yaml:"manifestDigest" json:"manifestDigest"`
	Artifacts          []ArtifactRef      `yaml:"artifacts" json:"artifacts"`
	CompatibleCore     string             `yaml:"compatibleCore" json:"compatibleCore"`
	ComponentType      string             `yaml:"componentType" json:"componentType"`
	CollectorKinds     []string           `yaml:"collectorKinds" json:"collectorKinds"`
	EmittedFacts       []FactClaim        `yaml:"emittedFacts" json:"emittedFacts"`
	ConsumedFacts      []FactClaim        `yaml:"consumedFacts,omitempty" json:"consumedFacts,omitempty"`
	EmittedGraph       EmittedGraph       `yaml:"emittedGraph,omitempty" json:"emittedGraph,omitempty"`
	ConsumerContracts  ConsumerContracts  `yaml:"consumerContracts" json:"consumerContracts"`
	Telemetry          Telemetry          `yaml:"telemetry" json:"telemetry"`
	Source             SourceRef          `yaml:"source" json:"source"`
	Review             ReviewRef          `yaml:"review" json:"review"`
	Provenance         Provenance         `yaml:"provenance" json:"provenance"`
	Conformance        ConformanceProof   `yaml:"conformance" json:"conformance"`
	Publication        Publication        `yaml:"publication" json:"publication"`
	CompatibilityBadge CompatibilityBadge `yaml:"compatibilityBadge" json:"compatibilityBadge"`
	Revocation         Revocation         `yaml:"revocation" json:"revocation"`
}

// ArtifactRef points at a digest-pinned artifact.
type ArtifactRef struct {
	Image string `yaml:"image" json:"image"`
}

// FactClaim declares an emitted fact family claimed by an index entry.
// Rule-pack consumedFacts reuse Kind and SchemaVersions; SourceConfidence is
// unused for consumed facts.
type FactClaim struct {
	Kind             string   `yaml:"kind" json:"kind"`
	SchemaVersions   []string `yaml:"schemaVersions" json:"schemaVersions"`
	SourceConfidence []string `yaml:"sourceConfidence" json:"sourceConfidence"`
}

// EmittedGraph declares the graph intents a rule-pack entry may propose.
type EmittedGraph struct {
	Nodes    []string `yaml:"nodes,omitempty" json:"nodes,omitempty"`
	Edges    []string `yaml:"edges,omitempty" json:"edges,omitempty"`
	Findings []string `yaml:"findings,omitempty" json:"findings,omitempty"`
}

// ConsumerContracts declares downstream consumers required by an entry.
type ConsumerContracts struct {
	Reducer ReducerContract `yaml:"reducer" json:"reducer"`
}

// ReducerContract names reducer phases expected by an entry.
type ReducerContract struct {
	Phases []string `yaml:"phases" json:"phases"`
}

// Telemetry declares extension-owned telemetry names.
type Telemetry struct {
	MetricsPrefix string `yaml:"metricsPrefix" json:"metricsPrefix"`
}

// SourceRef identifies the public source location for review.
type SourceRef struct {
	Repository string `yaml:"repository" json:"repository"`
}

// ReviewRef identifies the maintainer review evidence for the entry.
type ReviewRef struct {
	PR string `yaml:"pr" json:"pr"`
}

// Provenance declares the provenance posture required for the entry.
type Provenance struct {
	Required  bool   `yaml:"required" json:"required"`
	Mode      string `yaml:"mode" json:"mode"`
	Signature string `yaml:"signature" json:"signature"`
}

// ConformanceProof points at the reviewed extension conformance artifact.
type ConformanceProof struct {
	SchemaVersion string `yaml:"schemaVersion" json:"schemaVersion"`
	Status        string `yaml:"status" json:"status"`
	ProofURI      string `yaml:"proofUri" json:"proofUri"`
}

// Publication declares the marketplace publication state for an entry.
type Publication struct {
	Status string `yaml:"status" json:"status"`
}

// CompatibilityBadge records the deterministic badge inputs shown for an entry.
type CompatibilityBadge struct {
	ManifestAPIVersion  string `yaml:"manifestApiVersion" json:"manifestApiVersion"`
	ManifestDigest      string `yaml:"manifestDigest" json:"manifestDigest"`
	CompatibleCore      string `yaml:"compatibleCore" json:"compatibleCore"`
	ArtifactDigest      string `yaml:"artifactDigest" json:"artifactDigest"`
	SignatureStatus     string `yaml:"signatureStatus" json:"signatureStatus"`
	ProvenanceStatus    string `yaml:"provenanceStatus" json:"provenanceStatus"`
	RuntimeProtocol     string `yaml:"runtimeProtocol" json:"runtimeProtocol"`
	Adapter             string `yaml:"adapter" json:"adapter"`
	ConformanceProofURI string `yaml:"conformanceProofUri" json:"conformanceProofUri"`
	ConformanceStatus   string `yaml:"conformanceStatus" json:"conformanceStatus"`
	PolicyResult        string `yaml:"policyResult" json:"policyResult"`
}

// Revocation describes whether an entry is currently revoked.
type Revocation struct {
	Revoked bool   `yaml:"revoked" json:"revoked"`
	Reason  string `yaml:"reason,omitempty" json:"reason,omitempty"`
}

// Issue is one deterministic verifier finding.
type Issue struct {
	Code        IssueCode `json:"code"`
	Field       string    `json:"field"`
	ComponentID string    `json:"component_id,omitempty"`
	Message     string    `json:"message"`
}

// Report is the result of validating one index document.
type Report struct {
	Valid  bool    `json:"valid"`
	Issues []Issue `json:"issues,omitempty"`
}

// Options configures ValidateWithOptions.
type Options struct {
	// ReservedFactKinds, when non-nil, reports whether a fact kind is
	// core-owned/reserved and therefore cannot be claimed by non-first-party
	// entries. Entries published by "eshu-hq" on the "first-party" channel
	// bypass ReservedFactKinds, dotted-namespace, and cross-first-party
	// uniqueness checks for canonical fact kinds.
	ReservedFactKinds func(string) bool
}
