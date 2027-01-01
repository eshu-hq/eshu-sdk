// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package rulepack_test

import (
	"fmt"
	"strings"

	"github.com/eshu-hq/eshu-sdk/rulepack"
)

func ExampleDecode() {
	raw := []byte(`
api_version: correlation-pack/v1
metadata:
  name: example_pack
  version: 1.0.0
  domain: example
limits:
  max_rules: 8
  max_matches: 2
  max_for_each: 4
  max_intents: 100
  max_expression_depth: 4
  max_input_facts: 100
inputs:
  - name: items
    fact_kind: example_item
rules:
  - name: extract-item
    kind: extract_key
    input: items
    key: {ref: fact.attributes.id}
  - name: match-item
    kind: match
    left: extract-item
    max_matches: 1
  - name: admit-item
    kind: admit
    match: match-item
    when: {op: exists, left: {ref: left.attributes.id}}
    confidence: 0.95
    min_confidence: 0.9
retraction:
  key: {ref: left.id}
`)
	p, err := rulepack.Decode(raw)
	if err != nil {
		panic(err)
	}
	digest, err := p.Digest()
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s %s %v\n", p.Metadata.Name, p.TruthCeiling, strings.HasPrefix(digest, rulepack.DigestPrefix))
	// Output: example_pack derived true
}
