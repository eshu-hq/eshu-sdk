// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package componentgrant

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	manifestAPIVersion = "eshu.dev/v1alpha1"
	manifestKind       = "ComponentPackage"

	// ComponentTypeCollector identifies a collector component package.
	ComponentTypeCollector = "collector"

	// CollectorSDKProtocolV1Alpha1 is the collector SDK v1alpha1 protocol.
	CollectorSDKProtocolV1Alpha1 = "collector-sdk/v1alpha1"
	// CollectorSDKProtocolV1Alpha2 is the collector SDK v1alpha2 protocol.
	CollectorSDKProtocolV1Alpha2 = "collector-sdk/v1alpha2"
	// CollectorSDKProtocolV1Alpha3 is the collector SDK v1alpha3 protocol.
	CollectorSDKProtocolV1Alpha3 = "collector-sdk/v1alpha3"
	// CollectorSDKProtocolV1Alpha4 is the collector SDK v1alpha4 protocol.
	CollectorSDKProtocolV1Alpha4 = "collector-sdk/v1alpha4"

	// RuntimeAdapterOCI identifies an OCI container runtime adapter.
	RuntimeAdapterOCI = "oci"
	// RuntimeAdapterProcess identifies a process runtime adapter.
	RuntimeAdapterProcess = "process"
)

var (
	identifierPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*[a-z0-9]$|^[a-z0-9]$`)
	// semverPattern matches collector/conformance/manifest.go's
	// dependency-free version-shape check: a full MAJOR.MINOR.PATCH core
	// with optional pre-release and build metadata. This package must not
	// import golang.org/x/mod, so the pattern is duplicated deliberately.
	semverPattern         = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)
	artifactDigestPattern = regexp.MustCompile(`@sha256:[A-Fa-f0-9]{64}$`)
)

// Manifest is the top-level component package document. The YAML/JSON tags
// match the manifest.yaml files of the document-import and media-import
// collectors verbatim.
type Manifest struct {
	APIVersion string   `yaml:"apiVersion" json:"apiVersion"`
	Kind       string   `yaml:"kind" json:"kind"`
	Metadata   Metadata `yaml:"metadata" json:"metadata"`
	Spec       Spec     `yaml:"spec" json:"spec"`
}

// Metadata identifies one component package.
type Metadata struct {
	ID        string `yaml:"id" json:"id"`
	Name      string `yaml:"name" json:"name"`
	Publisher string `yaml:"publisher" json:"publisher"`
	Version   string `yaml:"version" json:"version"`
}

// Spec declares runtime compatibility and component-owned surfaces.
type Spec struct {
	CompatibleCore    string            `yaml:"compatibleCore" json:"compatibleCore"`
	ComponentType     string            `yaml:"componentType" json:"componentType"`
	CollectorKinds    []string          `yaml:"collectorKinds" json:"collectorKinds"`
	Runtime           RuntimeContract   `yaml:"runtime" json:"runtime"`
	Artifacts         []Artifact        `yaml:"artifacts" json:"artifacts"`
	EmittedFacts      []FactFamily      `yaml:"emittedFacts" json:"emittedFacts"`
	ConsumerContracts ConsumerContracts `yaml:"consumerContracts" json:"consumerContracts"`
	Telemetry         Telemetry         `yaml:"telemetry" json:"telemetry"`
}

// RuntimeContract declares the public SDK protocol and host adapter.
type RuntimeContract struct {
	SDKProtocol string `yaml:"sdkProtocol" json:"sdkProtocol"`
	Adapter     string `yaml:"adapter" json:"adapter"`
}

// Artifact points at one runnable component artifact.
type Artifact struct {
	Platform string `yaml:"platform" json:"platform"`
	Image    string `yaml:"image" json:"image"`
}

// FactFamily declares one emitted fact kind, schema versions, and source
// confidence values.
type FactFamily struct {
	Kind             string   `yaml:"kind" json:"kind"`
	PayloadSchemaRef string   `yaml:"payloadSchemaRef,omitempty" json:"payloadSchemaRef,omitempty"`
	SchemaVersions   []string `yaml:"schemaVersions" json:"schemaVersions"`
	SourceConfidence []string `yaml:"sourceConfidence" json:"sourceConfidence"`
}

// ConsumerContracts declares downstream runtime contracts required by the
// emitted fact kinds.
type ConsumerContracts struct {
	Reducer ReducerContract `yaml:"reducer" json:"reducer"`
}

// ReducerContract declares reducer phases expected by a component.
type ReducerContract struct {
	Phases []string `yaml:"phases" json:"phases"`
}

// Telemetry declares component telemetry naming.
type Telemetry struct {
	MetricsPrefix string `yaml:"metricsPrefix" json:"metricsPrefix"`
}

// ValidateWithGrants checks manifest identity, artifacts, and emitted fact
// families against the supplied producer grants and governed-kind set at
// the current UTC time. An empty governed set is an error: the governed
// set is a required caller decision, never a hidden default.
func (m Manifest) ValidateWithGrants(grants []ProducerGrant, governed []GovernedKind) error {
	return m.ValidateWithGrantsAt(grants, governed, time.Now().UTC())
}

// ValidateWithGrantsAt checks manifest identity, artifacts, and emitted
// fact families against grants evaluated at the given instant.
func (m Manifest) ValidateWithGrantsAt(grants []ProducerGrant, governed []GovernedKind, now time.Time) error {
	if len(governed) == 0 {
		return fmt.Errorf("governed kind set is required")
	}
	if err := m.validateIdentity(); err != nil {
		return err
	}
	return m.validateFactFamilies(grants, governed, now)
}

func (m Manifest) validateIdentity() error {
	if strings.TrimSpace(m.APIVersion) != manifestAPIVersion {
		return fmt.Errorf("apiVersion must be %q", manifestAPIVersion)
	}
	if strings.TrimSpace(m.Kind) != manifestKind {
		return fmt.Errorf("kind must be %q", manifestKind)
	}
	if err := validateIdentifier("metadata.id", m.Metadata.ID); err != nil {
		return err
	}
	if strings.TrimSpace(m.Metadata.Name) == "" {
		return fmt.Errorf("metadata.name is required")
	}
	if err := validateIdentifier("metadata.publisher", m.Metadata.Publisher); err != nil {
		return err
	}
	if err := validateSemverVersion("metadata.version", m.Metadata.Version); err != nil {
		return err
	}
	if strings.TrimSpace(m.Spec.CompatibleCore) == "" {
		return fmt.Errorf("spec.compatibleCore is required")
	}
	if strings.TrimSpace(m.Spec.ComponentType) != ComponentTypeCollector {
		return fmt.Errorf("spec.componentType must be %q", ComponentTypeCollector)
	}
	if len(m.Spec.CollectorKinds) == 0 {
		return fmt.Errorf("spec.collectorKinds must include at least one collector kind")
	}
	for _, kind := range m.Spec.CollectorKinds {
		if err := validateIdentifier("collector kind", kind); err != nil {
			return err
		}
	}
	if err := m.Spec.Runtime.Validate(); err != nil {
		return err
	}
	if len(m.Spec.Artifacts) == 0 {
		return fmt.Errorf("spec.artifacts must include at least one artifact")
	}
	for _, artifact := range m.Spec.Artifacts {
		if err := artifact.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func (m Manifest) validateFactFamilies(grants []ProducerGrant, governed []GovernedKind, now time.Time) error {
	if len(m.Spec.EmittedFacts) == 0 {
		return fmt.Errorf("spec.emittedFacts must declare at least one fact family")
	}
	granted := grantedKinds(m.Metadata.ID, m.Metadata.Version, m.Spec.CollectorKinds, grants, now)
	for _, family := range m.Spec.EmittedFacts {
		if err := family.validate(m.Metadata.ID, governed, granted); err != nil {
			return err
		}
	}
	return nil
}

// Validate checks the runtime SDK protocol and host adapter declaration.
func (r RuntimeContract) Validate() error {
	switch strings.TrimSpace(r.SDKProtocol) {
	case "":
		return fmt.Errorf("spec.runtime.sdkProtocol is required")
	case CollectorSDKProtocolV1Alpha1, CollectorSDKProtocolV1Alpha2, CollectorSDKProtocolV1Alpha3, CollectorSDKProtocolV1Alpha4:
	default:
		return fmt.Errorf("spec.runtime.sdkProtocol %q is unsupported", r.SDKProtocol)
	}
	switch strings.TrimSpace(r.Adapter) {
	case "":
		return fmt.Errorf("spec.runtime.adapter is required")
	case RuntimeAdapterOCI, RuntimeAdapterProcess:
		return nil
	default:
		return fmt.Errorf("spec.runtime.adapter %q is unsupported", r.Adapter)
	}
}

// Validate checks artifact fields: platform and image non-empty after
// trim, and image digest-pinned as <repository>@sha256:<64 hex> with a
// single @ and no whitespace.
func (a Artifact) Validate() error {
	if strings.TrimSpace(a.Platform) == "" {
		return fmt.Errorf("artifact platform is required")
	}
	if strings.TrimSpace(a.Image) == "" {
		return fmt.Errorf("artifact image is required")
	}
	if strings.Count(a.Image, "@") != 1 || strings.ContainsAny(a.Image, " \t\r\n") {
		return fmt.Errorf("artifact image must be digest pinned with sha256 and 64 hex characters")
	}
	if repo, _, _ := strings.Cut(a.Image, "@"); strings.TrimSpace(repo) == "" {
		return fmt.Errorf("artifact image must be digest pinned with sha256 and 64 hex characters")
	}
	if !artifactDigestPattern.MatchString(a.Image) {
		return fmt.Errorf("artifact image must be digest pinned with sha256 and 64 hex characters")
	}
	return nil
}

func (f FactFamily) validate(producerID string, governed []GovernedKind, granted map[string][]string) error {
	if err := validateIdentifier("fact kind", f.Kind); err != nil {
		return err
	}
	wantVersion, ok := GovernedSchemaVersion(governed, f.Kind)
	if !ok {
		return fmt.Errorf("fact kind %q is outside the governed set for %q", f.Kind, producerID)
	}
	if err := validatePayloadSchemaRef(f.PayloadSchemaRef, governed); err != nil {
		return fmt.Errorf("fact kind %q payloadSchemaRef: %w", f.Kind, err)
	}
	if len(f.SchemaVersions) == 0 {
		return fmt.Errorf("fact kind %q must declare at least one schema version", f.Kind)
	}
	covered := granted[strings.TrimSpace(f.Kind)]
	for _, version := range f.SchemaVersions {
		if strings.TrimSpace(version) == "" {
			return fmt.Errorf("fact kind %q has an empty schema version", f.Kind)
		}
		if version != wantVersion {
			return fmt.Errorf("fact kind %q schema version %q is outside the governed set (want %q) for %q", f.Kind, version, wantVersion, producerID)
		}
		if !slices.Contains(covered, version) {
			return fmt.Errorf("fact kind %q schema version %q has no live producer grant for %q", f.Kind, version, producerID)
		}
	}
	if len(f.SourceConfidence) == 0 {
		return fmt.Errorf("fact kind %q must declare at least one sourceConfidence value", f.Kind)
	}
	for _, confidence := range f.SourceConfidence {
		trimmed := strings.TrimSpace(confidence)
		if trimmed == "" {
			return fmt.Errorf("fact kind %q has an empty sourceConfidence value", f.Kind)
		}
		if confidence != trimmed {
			return fmt.Errorf("fact kind %q has non-canonical sourceConfidence value %q", f.Kind, confidence)
		}
		switch confidence {
		case "observed", "reported", "inferred", "derived":
		case "unknown":
			return fmt.Errorf("fact kind %q sourceConfidence must not declare unknown for new component output", f.Kind)
		default:
			return fmt.Errorf("fact kind %q sourceConfidence %q is invalid", f.Kind, confidence)
		}
	}
	return nil
}

// validatePayloadSchemaRef admits an empty ref or a ref naming one of the
// governed kinds. Eshu core remains the authority for the registry-wide
// fixture-pack allowlist; locally, a ref outside the governed set can
// never resolve for a component this validator admits.
func validatePayloadSchemaRef(ref string, governed []GovernedKind) error {
	trimmed := strings.TrimSpace(ref)
	if trimmed == "" {
		return nil
	}
	if ref != trimmed {
		return fmt.Errorf("%q must be canonical without surrounding whitespace", ref)
	}
	if err := validateIdentifier("payloadSchemaRef", trimmed); err != nil {
		return err
	}
	if _, ok := GovernedSchemaVersion(governed, trimmed); !ok {
		return fmt.Errorf("%q is not in the governed payloadSchemaRef allowlist", trimmed)
	}
	return nil
}

func validateIdentifier(field, value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fmt.Errorf("%s is required", field)
	}
	if value != trimmed {
		return fmt.Errorf("%s %q must be canonical without surrounding whitespace", field, value)
	}
	if !identifierPattern.MatchString(value) {
		return fmt.Errorf("%s %q must use lowercase letters, numbers, dots, underscores, or hyphens", field, value)
	}
	return nil
}

func validateSemverVersion(field, value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fmt.Errorf("%s is required", field)
	}
	if value != trimmed {
		return fmt.Errorf("%s %q must be canonical without surrounding whitespace", field, value)
	}
	if !semverPattern.MatchString(strings.TrimPrefix(trimmed, "v")) {
		return fmt.Errorf("%s %q must be a valid semantic version", field, value)
	}
	return nil
}
