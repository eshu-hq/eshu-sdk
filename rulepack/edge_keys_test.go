// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package rulepack_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eshu-hq/eshu-sdk/rulepack"
)

const compositeEdgePackYAML = `
api_version: correlation-pack/v1
metadata:
  name: composite_edge_ext
  version: 1.0.0
  domain: composite_edge_ext
limits:
  max_rules: 8
  max_matches: 4
  max_for_each: 16
  max_intents: 100
  max_expression_depth: 6
  max_input_facts: 100
inputs:
  - name: decls
    fact_kind: runtime_declaration.version
rules:
  - name: extract-decl
    kind: extract_key
    input: decls
    key: {ref: fact.id}
  - name: match-decl
    kind: match
    left: extract-decl
    max_matches: 1
  - name: admit-decl
    kind: admit
    match: match-decl
    when: {op: exists, left: {ref: left.attributes.repo_id}}
    confidence: 0.95
    min_confidence: 0.9
  - name: derive-decl
    kind: derive
    from: admit-decl
    emit: [decl-edge]
outputs:
  - name: decl-edge
    kind: edge
    label: DECLARES_RUNTIME
    from: {ref: left.attributes.repo_id}
    to_keys:
      repo_id: {ref: left.attributes.repo_id}
      relative_path: {ref: left.attributes.relative_path}
    edge_identity_keys: [pattern]
    properties:
      pattern: {ref: left.attributes.pattern}
retraction:
  key: {ref: left.id}
`

func TestEdgeCompositeKeysAndEdgeIdentityKeysValidation(t *testing.T) {
	t.Parallel()

	base, err := rulepack.Decode([]byte(compositeEdgePackYAML))
	if err != nil {
		t.Fatalf("Decode(compositeEdgePackYAML): %v", err)
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("Validate(compositeEdgePackYAML): %v", err)
	}

	clone := func(fn func(*rulepack.Pack)) rulepack.Pack {
		cp, err := rulepack.Decode([]byte(compositeEdgePackYAML))
		if err != nil {
			t.Fatal(err)
		}
		fn(&cp)
		return cp
	}
	bad := map[string]rulepack.Pack{
		"both to and to_keys": clone(func(p *rulepack.Pack) {
			p.Outputs[0].To = &rulepack.Expr{Ref: "left.id"}
		}),
		"neither to nor to_keys": clone(func(p *rulepack.Pack) {
			p.Outputs[0].ToKeys = nil
		}),
		"both from and from_keys": clone(func(p *rulepack.Pack) {
			p.Outputs[0].FromKeys = map[string]rulepack.Expr{"id": {Ref: "left.attributes.repo_id"}}
		}),
		"neither from nor from_keys": clone(func(p *rulepack.Pack) {
			p.Outputs[0].From = nil
		}),
		"from_keys invalid key name": clone(func(p *rulepack.Pack) {
			p.Outputs[0].From = nil
			p.Outputs[0].FromKeys = map[string]rulepack.Expr{"BAD NAME": {Ref: "left.attributes.repo_id"}}
		}),
		"to_keys unknown root": clone(func(p *rulepack.Pack) {
			p.Outputs[0].ToKeys["repo_id"] = rulepack.Expr{Ref: "nope.repo_id"}
		}),
		"edge_identity_key missing from properties": clone(func(p *rulepack.Pack) {
			p.Outputs[0].EdgeIdentityKeys = []string{"undeclared"}
		}),
		"duplicate edge_identity_key": clone(func(p *rulepack.Pack) {
			p.Outputs[0].EdgeIdentityKeys = []string{"pattern", "pattern"}
		}),
		"invalid edge_identity_key name": clone(func(p *rulepack.Pack) {
			p.Outputs[0].EdgeIdentityKeys = []string{"BAD NAME"}
		}),
		"too many edge_identity_keys": clone(func(p *rulepack.Pack) {
			keys := make([]string, rulepack.HardMaxFanIn+1)
			for i := range keys {
				keys[i] = fmt.Sprintf("k%d", i)
			}
			p.Outputs[0].EdgeIdentityKeys = keys
		}),
	}
	wantSub := map[string]string{
		"duplicate edge_identity_key": "duplicate",
		"too many edge_identity_keys": "more than",
	}
	for name, p := range bad {
		err := p.Validate()
		if !errors.Is(err, rulepack.ErrInvalid) {
			t.Errorf("%s: Validate() = %v, want ErrInvalid", name, err)
			continue
		}
		if sub, ok := wantSub[name]; ok && !strings.Contains(err.Error(), sub) {
			t.Errorf("%s: Validate() = %v, want substring %q", name, err, sub)
		}
	}
}

// TestLegacyPackDigestsUnchanged pins the canonical digests of the testdata
// packs as they hashed before the additive v0.2.0 fields existed. Every new
// field is omitempty, so a pack that does not use them must keep its digest;
// an operator pin taken against v0.1.0 stays valid.
func TestLegacyPackDigestsUnchanged(t *testing.T) {
	t.Parallel()

	want := map[string]string{
		"ec2_block_device_kms_posture.yaml": "sha256:264abfd9189cc341fdb52424033873598f811bb10254460d25438b704149a9bc",
		"ec2_uses_profile.yaml":             "sha256:5e3fb85cee87d92d9b5ce70251dc2cbde2ee8b98435c2eaf84645a68d7c7c16f",
		"iam_instance_profile_role.yaml":    "sha256:1a0093a302063166cfeefe317cb0901ebb210ad426f96822be151140ef8125b9",
		"s3_external_principal_grant.yaml":  "sha256:fae5408dec28caf99947d441385e0add42821e85b0bdfd936722c0fe75caf827",
		"s3_logs_to.yaml":                   "sha256:33ace527a312298b9acb25484d0d00ad51031071a0ba06863ff266263b462e16",
	}
	for name, digest := range want {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		p, err := rulepack.Decode(data)
		if err != nil {
			t.Fatalf("Decode(%s): %v", name, err)
		}
		got, err := p.Digest()
		if err != nil {
			t.Fatalf("Digest(%s): %v", name, err)
		}
		if got != digest {
			t.Errorf("Digest(%s) = %s, want %s", name, got, digest)
		}
	}
}

// TestCodeMetadataPackDigestsMatchCore pins the digests Eshu core computes for
// its bundled code-metadata packs, which use group_by_key, max_int collect,
// to_keys, and edge_identity_keys, and for the composite_edge_ownership
// conformance pack, which adds from_keys. Matching digests prove the SDK's
// canonical encoding places every new field exactly where core does, so a core
// host pinning these packs accepts the SDK's digest.
func TestCodeMetadataPackDigestsMatchCore(t *testing.T) {
	t.Parallel()

	want := map[string]string{
		"codeowners_ownership.yaml":           "sha256:13b5f4350c4bcfb8416b8ab563e0b241c740b4cf656aac535f39ebbfa3905f35",
		"runtime_declaration_projection.yaml": "sha256:08f4d17a35053fdc845ae385c37bf33aa88676dc7e5cb366f442fe5afaf4f247",
		"composite_edge_ownership.yaml":       "sha256:d3676f9ce22e54b81c867293f86a08467c7ec19619d042b95e881a461ade6b02",
	}
	for name, digest := range want {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		p, err := rulepack.Decode(data)
		if err != nil {
			t.Fatalf("Decode(%s): %v", name, err)
		}
		if err := p.Validate(); err != nil {
			t.Fatalf("Validate(%s): %v", name, err)
		}
		got, err := p.Digest()
		if err != nil {
			t.Fatalf("Digest(%s): %v", name, err)
		}
		if got != digest {
			t.Errorf("Digest(%s) = %s, want %s", name, got, digest)
		}
	}
}
