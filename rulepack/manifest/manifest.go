// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package manifest

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

var sha256DigestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// ManifestAPIVersion is the only manifest api_version this package accepts.
const ManifestAPIVersion = "rule-pack-manifest/v1"

// ManifestFileName is the manifest every pack directory carries beside its
// pack documents.
const ManifestFileName = "manifest.yaml"

// MaxManifestBytes, MaxPackFileBytes, and MaxManifestPacks cap what loaders
// read before any decode runs, so an oversized file cannot exhaust memory.
const (
	MaxManifestBytes = 1 << 20
	MaxPackFileBytes = 1 << 20
	MaxManifestPacks = 256
)

// ErrManifest wraps every manifest decode or validation failure.
var ErrManifest = errors.New("rule-pack manifest")

// PropertyType names the native graph value type a rule-pack manifest coerces
// a string-encoded intent property into before writing to the graph.
type PropertyType string

// Supported manifest property_types values.
const (
	PropertyTypeString     PropertyType = "string"
	PropertyTypeBool       PropertyType = "bool"
	PropertyTypeInt        PropertyType = "int"
	PropertyTypeStringList PropertyType = "string_list"
)

// Valid reports whether t is one of the supported property types.
func (t PropertyType) Valid() bool {
	switch t {
	case PropertyTypeString, PropertyTypeBool, PropertyTypeInt, PropertyTypeStringList:
		return true
	default:
		return false
	}
}

// Manifest lists the packs one directory (embedded or operator-supplied)
// contributes and the host-side wiring and grants each pack runs under. A pack
// document says what to correlate; the manifest says where it runs (domain,
// lane, readiness gate), what it may write (grants), and which digest the
// operator pinned.
type Manifest struct {
	APIVersion string  `yaml:"api_version" json:"api_version"`
	Packs      []Entry `yaml:"packs" json:"packs"`
}

// Entry is one pack's wiring and grants.
type Entry struct {
	// File is the pack document path relative to the manifest directory.
	File string `yaml:"file" json:"file"`
	// Digest pins the pack's canonical sha256 digest (rulepack.Pack.Digest).
	// Required for external packs; checked when set for embedded ones.
	Digest string `yaml:"digest,omitempty" json:"digest,omitempty"`
	// Domain is the reducer domain the pack's work items drain through.
	Domain string `yaml:"domain" json:"domain"`
	// WorkerLane is the canonical reducer worker lane that claims Domain.
	WorkerLane string `yaml:"worker_lane" json:"worker_lane"`
	// ReadinessKeyspace and ReadinessPhase name the graph-projection phase
	// that must be published before the pack runs. Both or neither.
	ReadinessKeyspace string `yaml:"readiness_keyspace,omitempty" json:"readiness_keyspace,omitempty"`
	ReadinessPhase    string `yaml:"readiness_phase,omitempty" json:"readiness_phase,omitempty"`
	// ReadinessEntityKeyPrefixes optionally lists one or more acceptance-unit
	// prefixes that must ALL be published for <prefix><scope_id> before the
	// pack runs. Requires ReadinessKeyspace and ReadinessPhase.
	ReadinessEntityKeyPrefixes []string `yaml:"readiness_entity_key_prefixes,omitempty" json:"readiness_entity_key_prefixes,omitempty"`
	// ProvenancePrefix namespaces node_properties provenance so the pack never
	// touches a node's primary provenance. Required with node_properties.
	ProvenancePrefix string `yaml:"provenance_prefix,omitempty" json:"provenance_prefix,omitempty"`
	// EvidenceSource stamps every write; defaults to reducer/rule-pack/<name>.
	EvidenceSource string `yaml:"evidence_source,omitempty" json:"evidence_source,omitempty"`
	// Grants lists the node labels and edge types the pack may write.
	Grants Grants `yaml:"grants" json:"grants"`
	// Edges binds each edge output's type to its endpoint labels and keys.
	Edges map[string]EdgeBinding `yaml:"edges,omitempty" json:"edges,omitempty"`
	// PropertyTypes optionally declares native graph property types
	// ("string", "bool", "int", "string_list") keyed by graph property name.
	PropertyTypes map[string]PropertyType `yaml:"property_types,omitempty" json:"property_types,omitempty"`
	// PublishKeyspace and PublishPhase, when set together, publish that
	// canonical-nodes phase after a successful write (including an empty
	// generation). Node-creating packs that gate a later edge slice need this.
	PublishKeyspace string `yaml:"publish_keyspace,omitempty" json:"publish_keyspace,omitempty"`
	PublishPhase    string `yaml:"publish_phase,omitempty" json:"publish_phase,omitempty"`
	// RetractNodes controls scope-fenced node deletion. Nil defaults to true.
	// Shared identity nodes such as CidrBlock set this false so one scope
	// cannot delete a node another scope still references.
	RetractNodes *bool `yaml:"retract_nodes,omitempty" json:"retract_nodes,omitempty"`
	// DeltaRetraction optionally enables repository-scoped delta-aware
	// retraction driven by repository facts in the same snapshot.
	DeltaRetraction *DeltaRetraction `yaml:"delta_retraction,omitempty" json:"delta_retraction,omitempty"`
	// AdoptLegacyOwner optionally opts an embedded first-party pack into
	// adopting pre-migration nodes and edges that carry the exact same
	// evidence_source and no rule_pack owner. Hosts reject it for external
	// packs.
	AdoptLegacyOwner bool `yaml:"adopt_legacy_owner,omitempty" json:"adopt_legacy_owner,omitempty"`
	// AdoptUnownedStubLabels optionally lists node labels whose pre-migration
	// stubs carry neither evidence_source nor rule_pack and may be adopted on
	// match. Requires adopt_legacy_owner: true. Hosts additionally require an
	// embedded pack, a node_labels grant, and a host-owned allow-list.
	AdoptUnownedStubLabels []string `yaml:"adopt_unowned_stub_labels,omitempty" json:"adopt_unowned_stub_labels,omitempty"`
	// RequireEdgeEndpoints asks the host to fail closed with a retryable
	// not-ready error when fewer edge rows matched their endpoints than were
	// submitted, instead of silently dropping edges whose endpoint node has
	// not committed yet. Hosts require the pack to have an edge output.
	RequireEdgeEndpoints bool `yaml:"require_edge_endpoints,omitempty" json:"require_edge_endpoints,omitempty"`
}

// Grants is the closed set of graph vocabulary a pack may write.
//
// NodeLabels are the only labels a pack's node outputs may CREATE. Labels are
// labels the pack may reference: edge endpoints and node_properties targets.
// Granting a label for reference never grants creating it.
type Grants struct {
	NodeLabels []string `yaml:"node_labels,omitempty" json:"node_labels,omitempty"`
	Labels     []string `yaml:"labels,omitempty" json:"labels,omitempty"`
	EdgeTypes  []string `yaml:"edge_types,omitempty" json:"edge_types,omitempty"`
}

// EdgeBinding names the endpoint node labels and identity keys of one edge
// type, which the pack document does not carry. Each endpoint sets either its
// single key (source_key/target_key) or composite key list
// (source_keys/target_keys). PreserveForeignTargetOwner optionally fences edge
// MERGE execution on target node ownership (requires target_label in
// grants.node_labels) so edges are never created or modified on foreign-owned
// or unowned target nodes.
type EdgeBinding struct {
	SourceLabel                string   `yaml:"source_label" json:"source_label"`
	SourceKey                  string   `yaml:"source_key,omitempty" json:"source_key,omitempty"`
	SourceKeys                 []string `yaml:"source_keys,omitempty" json:"source_keys,omitempty"`
	TargetLabel                string   `yaml:"target_label" json:"target_label"`
	TargetKey                  string   `yaml:"target_key,omitempty" json:"target_key,omitempty"`
	TargetKeys                 []string `yaml:"target_keys,omitempty" json:"target_keys,omitempty"`
	PreserveForeignTargetOwner bool     `yaml:"preserve_foreign_target_owner,omitempty" json:"preserve_foreign_target_owner,omitempty"`
}

// SourceIdentityKeys returns the source endpoint's identity keys: SourceKeys
// when set, else SourceKey as a one-element list, else nil.
func (b EdgeBinding) SourceIdentityKeys() []string {
	return identityKeys(b.SourceKey, b.SourceKeys)
}

// TargetIdentityKeys returns the target endpoint's identity keys: TargetKeys
// when set, else TargetKey as a one-element list, else nil.
func (b EdgeBinding) TargetIdentityKeys() []string {
	return identityKeys(b.TargetKey, b.TargetKeys)
}

func identityKeys(single string, composite []string) []string {
	if len(composite) > 0 {
		return slices.Clone(composite)
	}
	if single != "" {
		return []string{single}
	}
	return nil
}

// DecodeManifest strictly parses a manifest document. Unknown fields, a second
// document, oversized payloads, and an unsupported api_version are errors.
func DecodeManifest(data []byte) (Manifest, error) {
	if len(data) > MaxManifestBytes {
		return Manifest{}, fmt.Errorf("%w: document exceeds %d bytes", ErrManifest, MaxManifestBytes)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("%w: %w", ErrManifest, err)
	}
	var extra yaml.Node
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Manifest{}, fmt.Errorf("%w: unexpected second document", ErrManifest)
	}
	if m.APIVersion != ManifestAPIVersion {
		return Manifest{}, fmt.Errorf("%w: api_version %q, want %q", ErrManifest, m.APIVersion, ManifestAPIVersion)
	}
	if len(m.Packs) > MaxManifestPacks {
		return Manifest{}, fmt.Errorf("%w: more than %d packs", ErrManifest, MaxManifestPacks)
	}
	return m, nil
}

// Validate checks manifest structural invariants that do not depend on host
// phase or lane registries: api_version, pack count bound, required entry
// fields (valid relative file path, unique domain, worker_lane), optional
// canonical sha256 digest shape, paired readiness and publish phase fields
// with non-blank values and prefixes, complete edge bindings (exactly one of
// the single or composite key per endpoint, a granted node label behind
// preserve_foreign_target_owner), legacy-owner adoption prerequisites, the
// delta_retraction mode shape, and known property types.
func (m Manifest) Validate() error {
	if m.APIVersion != ManifestAPIVersion {
		return fmt.Errorf("%w: api_version %q, want %q", ErrManifest, m.APIVersion, ManifestAPIVersion)
	}
	if len(m.Packs) > MaxManifestPacks {
		return fmt.Errorf("%w: more than %d packs", ErrManifest, MaxManifestPacks)
	}
	seenDomains := make(map[string]int, len(m.Packs))
	for i, e := range m.Packs {
		file := strings.TrimSpace(e.File)
		if file == "" {
			return fmt.Errorf("%w: packs[%d].file is required", ErrManifest, i)
		}
		if file != e.File || !fs.ValidPath(file) || file == "." {
			return fmt.Errorf("%w: packs[%d].file %q must be a clean relative path", ErrManifest, i, e.File)
		}
		if e.Digest != "" && !sha256DigestPattern.MatchString(e.Digest) {
			return fmt.Errorf("%w: packs[%d].digest %q must match sha256:<64 lowercase hex>", ErrManifest, i, e.Digest)
		}
		domain := strings.TrimSpace(e.Domain)
		if domain == "" {
			return fmt.Errorf("%w: packs[%d].domain is required", ErrManifest, i)
		}
		if prev, dup := seenDomains[domain]; dup {
			return fmt.Errorf("%w: packs[%d].domain %q duplicates packs[%d]", ErrManifest, i, domain, prev)
		}
		seenDomains[domain] = i
		if strings.TrimSpace(e.WorkerLane) == "" {
			return fmt.Errorf("%w: packs[%d].worker_lane is required", ErrManifest, i)
		}
		if e.ReadinessKeyspace != "" && strings.TrimSpace(e.ReadinessKeyspace) == "" {
			return fmt.Errorf("%w: packs[%d].readiness_keyspace must not be blank", ErrManifest, i)
		}
		if e.ReadinessPhase != "" && strings.TrimSpace(e.ReadinessPhase) == "" {
			return fmt.Errorf("%w: packs[%d].readiness_phase must not be blank", ErrManifest, i)
		}
		hasKS := e.ReadinessKeyspace != ""
		hasPhase := e.ReadinessPhase != ""
		if hasKS != hasPhase {
			return fmt.Errorf("%w: packs[%d] readiness_keyspace and readiness_phase must be set together", ErrManifest, i)
		}
		if e.PublishKeyspace != "" && strings.TrimSpace(e.PublishKeyspace) == "" {
			return fmt.Errorf("%w: packs[%d].publish_keyspace must not be blank", ErrManifest, i)
		}
		if e.PublishPhase != "" && strings.TrimSpace(e.PublishPhase) == "" {
			return fmt.Errorf("%w: packs[%d].publish_phase must not be blank", ErrManifest, i)
		}
		hasPubKS := e.PublishKeyspace != ""
		hasPubPhase := e.PublishPhase != ""
		if hasPubKS != hasPubPhase {
			return fmt.Errorf("%w: packs[%d] publish_keyspace and publish_phase must be set together", ErrManifest, i)
		}
		if len(e.ReadinessEntityKeyPrefixes) > 0 && !hasKS {
			return fmt.Errorf("%w: packs[%d] readiness_entity_key_prefixes requires readiness_keyspace and readiness_phase", ErrManifest, i)
		}
		for j, pfx := range e.ReadinessEntityKeyPrefixes {
			if strings.TrimSpace(pfx) == "" {
				return fmt.Errorf("%w: packs[%d].readiness_entity_key_prefixes[%d] must not be blank", ErrManifest, i, j)
			}
		}
		if err := validateEdges(i, e); err != nil {
			return err
		}
		if err := validateAdoption(i, e); err != nil {
			return err
		}
		if e.DeltaRetraction != nil {
			if err := validateDeltaRetraction(i, *e.DeltaRetraction); err != nil {
				return err
			}
		}
		for prop, pt := range e.PropertyTypes {
			if !pt.Valid() {
				return fmt.Errorf("%w: packs[%d].property_types[%q] has unknown type %q", ErrManifest, i, prop, pt)
			}
		}
	}
	return nil
}
