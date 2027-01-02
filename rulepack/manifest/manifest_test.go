// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package manifest_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack/manifest"
)

const validManifestYAML = `
api_version: rule-pack-manifest/v1
packs:
  - file: aws/ec2_uses_profile.yaml
    digest: sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
    domain: aws_resource_relationship
    worker_lane: cloud_resource_relationship
    readiness_keyspace: aws
    readiness_phase: canonical_nodes_committed
    readiness_entity_key_prefixes:
      - "aws_resource_materialization:"
    provenance_prefix: ec2_profile_
    evidence_source: reducer/rule-pack/ec2_uses_profile
    grants:
      node_labels: [CloudResource]
      labels: [CloudResource]
      edge_types: [USES_PROFILE]
    edges:
      USES_PROFILE:
        source_label: CloudResource
        source_key: uid
        target_label: CloudResource
        target_key: uid
    property_types:
      source_fact: string
      encrypted: bool
      count: int
      tags: string_list
`

func TestDecodeManifestValid(t *testing.T) {
	t.Parallel()

	m, err := manifest.DecodeManifest([]byte(validManifestYAML))
	if err != nil {
		t.Fatalf("DecodeManifest() error = %v", err)
	}
	if err := m.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if len(m.Packs) != 1 {
		t.Fatalf("len(Packs) = %d, want 1", len(m.Packs))
	}
	e := m.Packs[0]
	if e.File != "aws/ec2_uses_profile.yaml" || e.Domain != "aws_resource_relationship" || e.WorkerLane != "cloud_resource_relationship" {
		t.Fatalf("entry = %+v", e)
	}
	if e.PropertyTypes["tags"] != manifest.PropertyTypeStringList {
		t.Fatalf("property_types[tags] = %q, want string_list", e.PropertyTypes["tags"])
	}
}

func TestDecodeManifestRejectsInvalidInputs(t *testing.T) {
	t.Parallel()

	var tooMany strings.Builder
	tooMany.WriteString("api_version: rule-pack-manifest/v1\npacks:\n")
	for range manifest.MaxManifestPacks + 1 {
		tooMany.WriteString("  - file: a.yaml\n    domain: d\n    worker_lane: l\n")
	}

	cases := []struct {
		name string
		data []byte
		want string
	}{
		{"oversized", bytes.Repeat([]byte("a"), manifest.MaxManifestBytes+1), "exceeds"},
		{"unknown field", []byte(validManifestYAML + "\nextra: true\n"), "extra"},
		{"second document", []byte(validManifestYAML + "\n---\n" + validManifestYAML), "second document"},
		{"wrong api version", []byte("api_version: rule-pack-manifest/v2\npacks: []\n"), "api_version"},
		{"too many packs", []byte(tooMany.String()), "more than"},
		{"invalid yaml", []byte(":::bad"), "rule-pack manifest"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := manifest.DecodeManifest(tc.data)
			if !errors.Is(err, manifest.ErrManifest) {
				t.Fatalf("DecodeManifest() error = %v, want ErrManifest", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want mention of %q", err, tc.want)
			}
		})
	}
}

func TestManifestValidateRejectsStructuralViolations(t *testing.T) {
	t.Parallel()

	base, err := manifest.DecodeManifest([]byte(validManifestYAML))
	if err != nil {
		t.Fatal(err)
	}
	clone := func(fn func(*manifest.Manifest)) manifest.Manifest {
		m := base
		m.Packs = append([]manifest.Entry(nil), base.Packs...)
		m.Packs[0].Edges = map[string]manifest.EdgeBinding{"USES_PROFILE": base.Packs[0].Edges["USES_PROFILE"]}
		m.Packs[0].PropertyTypes = map[string]manifest.PropertyType{"source_fact": manifest.PropertyTypeString}
		fn(&m)
		return m
	}
	cases := map[string]manifest.Manifest{
		"bad api_version": clone(func(m *manifest.Manifest) { m.APIVersion = "other" }),
		"too many packs": clone(func(m *manifest.Manifest) {
			m.Packs = make([]manifest.Entry, manifest.MaxManifestPacks+1)
		}),
		"blank file":         clone(func(m *manifest.Manifest) { m.Packs[0].File = " " }),
		"parent escape file": clone(func(m *manifest.Manifest) { m.Packs[0].File = "../../etc/passwd" }),
		"absolute file":      clone(func(m *manifest.Manifest) { m.Packs[0].File = "/etc/passwd" }),
		"dot file":           clone(func(m *manifest.Manifest) { m.Packs[0].File = "." }),
		"malformed digest":   clone(func(m *manifest.Manifest) { m.Packs[0].Digest = "nope" }),
		"duplicate domain": clone(func(m *manifest.Manifest) {
			second := m.Packs[0]
			second.File = "aws/other.yaml"
			m.Packs = append(m.Packs, second)
		}),
		"blank readiness prefix": clone(func(m *manifest.Manifest) {
			m.Packs[0].ReadinessEntityKeyPrefixes = []string{"aws_resource_materialization:", "  "}
		}),
		"blank domain": clone(func(m *manifest.Manifest) { m.Packs[0].Domain = "" }),
		"blank lane":   clone(func(m *manifest.Manifest) { m.Packs[0].WorkerLane = "" }),
		"keyspace without phase": clone(func(m *manifest.Manifest) {
			m.Packs[0].ReadinessPhase = ""
		}),
		"publish keyspace without phase": clone(func(m *manifest.Manifest) {
			m.Packs[0].PublishKeyspace = "aws"
			m.Packs[0].PublishPhase = ""
		}),
		"publish phase without keyspace": clone(func(m *manifest.Manifest) {
			m.Packs[0].PublishKeyspace = ""
			m.Packs[0].PublishPhase = "canonical_nodes_committed"
		}),
		"whitespace publish keyspace": clone(func(m *manifest.Manifest) {
			m.Packs[0].PublishKeyspace = " "
			m.Packs[0].PublishPhase = ""
		}),
		"whitespace publish phase": clone(func(m *manifest.Manifest) {
			m.Packs[0].PublishKeyspace = "aws"
			m.Packs[0].PublishPhase = " "
		}),
		"whitespace readiness keyspace": clone(func(m *manifest.Manifest) {
			m.Packs[0].ReadinessKeyspace = " "
			m.Packs[0].ReadinessPhase = ""
		}),
		"whitespace readiness phase": clone(func(m *manifest.Manifest) {
			m.Packs[0].ReadinessKeyspace = "aws"
			m.Packs[0].ReadinessPhase = " "
		}),
		"prefixes without keyspace": clone(func(m *manifest.Manifest) {
			m.Packs[0].ReadinessKeyspace = ""
			m.Packs[0].ReadinessPhase = ""
		}),
		"incomplete edge binding": clone(func(m *manifest.Manifest) {
			m.Packs[0].Edges["USES_PROFILE"] = manifest.EdgeBinding{SourceLabel: "CloudResource"}
		}),
		"unknown property type": clone(func(m *manifest.Manifest) {
			m.Packs[0].PropertyTypes["bad"] = "float"
		}),
	}
	for name, m := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if err := m.Validate(); !errors.Is(err, manifest.ErrManifest) {
				t.Fatalf("Validate() = %v, want ErrManifest", err)
			}
		})
	}
}

func TestPropertyTypeValid(t *testing.T) {
	t.Parallel()

	for _, pt := range []manifest.PropertyType{
		manifest.PropertyTypeString,
		manifest.PropertyTypeBool,
		manifest.PropertyTypeInt,
		manifest.PropertyTypeStringList,
	} {
		if !pt.Valid() {
			t.Errorf("%q.Valid() = false, want true", pt)
		}
	}
	if manifest.PropertyType("float").Valid() {
		t.Error(`PropertyType("float").Valid() = true, want false`)
	}
}

func TestDecodeManifestPublishAndRetractNodes(t *testing.T) {
	t.Parallel()

	const raw = `
api_version: rule-pack-manifest/v1
packs:
  - file: aws/cidr_blocks.yaml
    digest: sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
    domain: aws_cidr_block
    worker_lane: cloud_resource_relationship
    publish_keyspace: aws
    publish_phase: canonical_nodes_committed
    retract_nodes: false
    grants:
      node_labels: [CidrBlock]
`
	m, err := manifest.DecodeManifest([]byte(raw))
	if err != nil {
		t.Fatalf("DecodeManifest() error = %v", err)
	}
	if err := m.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	e := m.Packs[0]
	if e.PublishKeyspace != "aws" || e.PublishPhase != "canonical_nodes_committed" {
		t.Fatalf("publish = (%q, %q), want (aws, canonical_nodes_committed)", e.PublishKeyspace, e.PublishPhase)
	}
	if e.RetractNodes == nil || *e.RetractNodes {
		t.Fatalf("RetractNodes = %v, want pointer to false", e.RetractNodes)
	}
}

func TestEdgeBindingIdentityKeysClone(t *testing.T) {
	t.Parallel()

	b := manifest.EdgeBinding{
		SourceLabel: "File",
		SourceKeys:  []string{"repo_id", "relative_path"},
		TargetLabel: "CloudResource",
		TargetKeys:  []string{"account_id", "uid"},
	}
	gotSrc := b.SourceIdentityKeys()
	gotDst := b.TargetIdentityKeys()
	gotSrc[0] = "MUTATED"
	gotDst[0] = "MUTATED"
	if b.SourceKeys[0] != "repo_id" {
		t.Fatalf("SourceKeys mutated through SourceIdentityKeys(): %v", b.SourceKeys)
	}
	if b.TargetKeys[0] != "account_id" {
		t.Fatalf("TargetKeys mutated through TargetIdentityKeys(): %v", b.TargetKeys)
	}
}
