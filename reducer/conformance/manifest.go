// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/eshu-hq/eshu-sdk/reducer"
)

const (
	manifestAPIVersion = "eshu.dev/v1alpha1"
	manifestKind       = "ComponentPackage"

	// ComponentTypeReducer identifies a component that proposes graph intents
	// from durable facts. It is the only component type this harness evaluates.
	ComponentTypeReducer = "reducer"

	// RuntimeAdapterOCI identifies a digest-pinned OCI artifact launched by a
	// core-owned extension host.
	RuntimeAdapterOCI = "oci"
	// RuntimeAdapterProcess identifies a local process adapter used only by
	// explicit host wiring.
	RuntimeAdapterProcess = "process"
)

var (
	identifierPattern     = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*[a-z0-9]$|^[a-z0-9]$`)
	semverPattern         = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)
	artifactDigestPattern = regexp.MustCompile(`@sha256:[A-Fa-f0-9]{64}$`)
	// coreRangeComparatorPattern matches one space-separated compatibleCore
	// comparator: an optional operator plus a 1-3 segment version with an
	// optional pre-release or build suffix.
	coreRangeComparatorPattern = regexp.MustCompile(`^(>=|<=|>|<|=)?[0-9]+(\.[0-9]+){0,2}([-+][0-9A-Za-z.-]+)?$`)
)

// Manifest is the portable subset of a reducer ComponentPackage document the
// harness needs. It carries yaml and json struct tags so an out-of-tree
// package can decode its own manifest.yaml into this type without importing
// Eshu internals.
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

// Spec declares runtime compatibility, input facts, the graph surface, and
// quotas.
type Spec struct {
	CompatibleCore string          `yaml:"compatibleCore" json:"compatibleCore"`
	ComponentType  string          `yaml:"componentType" json:"componentType"`
	Runtime        RuntimeContract `yaml:"runtime" json:"runtime"`
	Artifacts      []Artifact      `yaml:"artifacts" json:"artifacts"`
	InputFacts     []InputFact     `yaml:"inputFacts" json:"inputFacts"`
	Graph          GraphSurface    `yaml:"graph" json:"graph"`
	Quotas         ManifestQuotas  `yaml:"quotas" json:"quotas"`
	Telemetry      Telemetry       `yaml:"telemetry,omitempty" json:"telemetry,omitempty"`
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

// InputFact declares one input fact kind and the schema versions accepted.
type InputFact struct {
	Kind           string   `yaml:"kind" json:"kind"`
	SchemaVersions []string `yaml:"schemaVersions" json:"schemaVersions"`
}

// GraphSurface declares the node labels, relationship types, and finding kinds
// the reducer may propose.
type GraphSurface struct {
	Labels       []string `yaml:"labels,omitempty" json:"labels,omitempty"`
	EdgeTypes    []string `yaml:"edgeTypes,omitempty" json:"edgeTypes,omitempty"`
	FindingKinds []string `yaml:"findingKinds,omitempty" json:"findingKinds,omitempty"`
}

// ManifestQuotas declares the largest quotas the reducer is built to honor.
type ManifestQuotas struct {
	MaxFactsPerGeneration int `yaml:"maxFactsPerGeneration" json:"maxFactsPerGeneration"`
	MaxIntentsPerClaim    int `yaml:"maxIntentsPerClaim" json:"maxIntentsPerClaim"`
	MaxBytesPerIntent     int `yaml:"maxBytesPerIntent" json:"maxBytesPerIntent"`
}

// Telemetry declares component-owned telemetry surfaces.
type Telemetry struct {
	MetricsPrefix string `yaml:"metricsPrefix,omitempty" json:"metricsPrefix,omitempty"`
}

// Contract derives the host-side reducer.Contract from the manifest's declared
// input facts and graph surface. The harness requires every fixture request to
// carry exactly this contract.
func (m Manifest) Contract() reducer.Contract {
	facts := make([]reducer.FactDeclaration, 0, len(m.Spec.InputFacts))
	for _, fact := range m.Spec.InputFacts {
		facts = append(facts, reducer.FactDeclaration{
			Kind:           fact.Kind,
			SchemaVersions: append([]string(nil), fact.SchemaVersions...),
		})
	}
	return reducer.Contract{
		ProtocolVersion: reducer.ProtocolVersionV1Alpha1,
		Facts:           facts,
		Labels:          append([]string(nil), m.Spec.Graph.Labels...),
		EdgeTypes:       append([]string(nil), m.Spec.Graph.EdgeTypes...),
		FindingKinds:    append([]string(nil), m.Spec.Graph.FindingKinds...),
	}
}

// Quotas returns the manifest quotas as reducer.Quotas.
func (m Manifest) Quotas() reducer.Quotas {
	return reducer.Quotas{
		MaxFactsPerGeneration: m.Spec.Quotas.MaxFactsPerGeneration,
		MaxIntentsPerClaim:    m.Spec.Quotas.MaxIntentsPerClaim,
		MaxBytesPerIntent:     m.Spec.Quotas.MaxBytesPerIntent,
	}
}

// Validate enforces the proof-metadata contract a reducer package must satisfy
// before fixture conformance is meaningful: stable identity, a pinned core
// range, reducer-sdk/v1alpha1 on a known adapter, a digest-pinned artifact, the
// declared input facts and graph surface, and bounded quotas.
func (m Manifest) Validate() error {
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
	if !semverPattern.MatchString(strings.TrimSpace(m.Metadata.Version)) {
		return fmt.Errorf("metadata.version %q must be semantic version", m.Metadata.Version)
	}
	if err := validateCompatibleCoreRange(m.Spec.CompatibleCore); err != nil {
		return err
	}
	if strings.TrimSpace(m.Spec.ComponentType) != ComponentTypeReducer {
		return fmt.Errorf("spec.componentType must be %q", ComponentTypeReducer)
	}
	if err := m.Spec.Runtime.validate(); err != nil {
		return err
	}
	if len(m.Spec.Artifacts) == 0 {
		return fmt.Errorf("spec.artifacts must include at least one artifact")
	}
	for _, artifact := range m.Spec.Artifacts {
		if err := artifact.validate(); err != nil {
			return err
		}
	}
	if err := m.Contract().Validate(); err != nil {
		return fmt.Errorf("spec.inputFacts and spec.graph: %w", err)
	}
	if err := m.Quotas().Validate(); err != nil {
		return fmt.Errorf("spec.quotas: %w", err)
	}
	return nil
}

func (r RuntimeContract) validate() error {
	switch strings.TrimSpace(r.SDKProtocol) {
	case "":
		return fmt.Errorf("spec.runtime.sdkProtocol is required")
	case reducer.ProtocolVersionV1Alpha1:
	default:
		return fmt.Errorf("spec.runtime.sdkProtocol %q is unsupported", r.SDKProtocol)
	}
	switch strings.TrimSpace(r.Adapter) {
	case RuntimeAdapterOCI, RuntimeAdapterProcess:
		return nil
	case "":
		return fmt.Errorf("spec.runtime.adapter is required")
	default:
		return fmt.Errorf("spec.runtime.adapter %q is unsupported", r.Adapter)
	}
}

func (a Artifact) validate() error {
	if strings.TrimSpace(a.Platform) == "" {
		return fmt.Errorf("artifact platform is required")
	}
	if strings.TrimSpace(a.Image) == "" {
		return fmt.Errorf("artifact image is required")
	}
	if !artifactDigestPattern.MatchString(a.Image) {
		return fmt.Errorf("artifact image %q must be digest pinned with sha256 and 64 hex characters", a.Image)
	}
	return nil
}

// validateCompatibleCoreRange rejects a missing or malformed compatibleCore
// range. It validates comparator syntax only, not whether a given core
// satisfies the range.
func validateCompatibleCoreRange(rangeExpression string) error {
	fields := strings.Fields(rangeExpression)
	if len(fields) == 0 {
		return fmt.Errorf("spec.compatibleCore is required")
	}
	for _, field := range fields {
		if !coreRangeComparatorPattern.MatchString(field) {
			return fmt.Errorf("spec.compatibleCore comparator %q is invalid", field)
		}
	}
	return nil
}

func validateIdentifier(field, value string) error {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return fmt.Errorf("%s is required", field)
	}
	if !identifierPattern.MatchString(trimmed) {
		return fmt.Errorf("%s %q must use lowercase letters, numbers, dots, underscores, or hyphens", field, value)
	}
	return nil
}
