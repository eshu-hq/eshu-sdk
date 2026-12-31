// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	collector "github.com/eshu-hq/eshu-sdk/collector"
)

const (
	canonicalGenerationIDPrefix = "canonical-generation"
	canonicalDerivedHashLen     = 16
	canonicalIndent             = "  "
	canonicalPayloadKey         = "payload"
)

func canonicalizeProducerResult(result collector.Result, hostRewrites map[string]string) (any, []byte, error) {
	replacer, err := buildHostReplacer(hostRewrites)
	if err != nil {
		return nil, nil, err
	}
	raw, err := json.Marshal(result)
	if err != nil {
		return nil, nil, fmt.Errorf("marshal producer fixture result: %w", err)
	}
	return canonicalizeProducerJSON(raw, replacer)
}

func canonicalizeProducerJSON(raw []byte, replacer *strings.Replacer) (any, []byte, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return nil, nil, fmt.Errorf("decode producer fixture JSON: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, nil, errors.New("decode producer fixture JSON: unexpected trailing content")
	}

	defaultScopeID := extractRootScopeID(decoded, replacer)
	transformed := transformCanonicalValue(decoded, defaultScopeID, replacer, false, false)

	encoded, err := marshalCanonicalIndent(transformed)
	if err != nil {
		return nil, nil, err
	}
	return transformed, append(encoded, '\n'), nil
}

func buildHostReplacer(rewrites map[string]string) (*strings.Replacer, error) {
	if len(rewrites) == 0 {
		return nil, nil
	}
	keys := make([]string, 0, len(rewrites))
	for k := range rewrites {
		if k == "" {
			return nil, errors.New("producer fixture HostRewrites must not contain an empty key")
		}
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}
		return keys[i] < keys[j]
	})
	pairs := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		pairs = append(pairs, k, rewrites[k])
	}
	return strings.NewReplacer(pairs...), nil
}

func extractRootScopeID(root any, replacer *strings.Replacer) string {
	doc, ok := root.(map[string]any)
	if !ok {
		return ""
	}
	claim, ok := doc["claim"].(map[string]any)
	if !ok {
		return ""
	}
	scope, ok := claim["scope"].(map[string]any)
	if !ok {
		return ""
	}
	id, _ := scope["id"].(string)
	if replacer != nil && id != "" {
		return replacer.Replace(id)
	}
	return id
}

func scopeIDForObject(obj map[string]any, defaultScopeID string, replacer *strings.Replacer) string {
	if id, ok := obj["scope_id"].(string); ok && id != "" {
		if replacer != nil {
			return replacer.Replace(id)
		}
		return id
	}
	if scope, ok := obj["scope"].(map[string]any); ok {
		if id, ok := scope["id"].(string); ok && id != "" {
			if replacer != nil {
				return replacer.Replace(id)
			}
			return id
		}
	}
	return defaultScopeID
}

func derivedGenerationID(scopeID string) string {
	if scopeID == "" {
		return canonicalGenerationIDPrefix
	}
	sum := sha256.Sum256([]byte(scopeID))
	return canonicalGenerationIDPrefix + "-" + hex.EncodeToString(sum[:])[:canonicalDerivedHashLen]
}

func transformCanonicalValue(value any, defaultScopeID string, replacer *strings.Replacer, inPayload, inGeneration bool) any {
	switch typed := value.(type) {
	case string:
		if replacer != nil {
			return replacer.Replace(typed)
		}
		return typed
	case map[string]any:
		out := make(map[string]any, len(typed))
		effectiveScopeID := defaultScopeID
		if !inPayload {
			effectiveScopeID = scopeIDForObject(typed, defaultScopeID, replacer)
		}
		for key, child := range typed {
			if !inPayload {
				switch {
				case key == "observed_at":
					out[key] = CanonicalObservedAt
					continue
				case key == "generation_id":
					out[key] = derivedGenerationID(effectiveScopeID)
					continue
				case inGeneration && key == "id":
					out[key] = derivedGenerationID(effectiveScopeID)
					continue
				}
			}
			childInPayload := inPayload || key == canonicalPayloadKey
			childInGeneration := !childInPayload && key == "generation"
			transformed := transformCanonicalValue(child, defaultScopeID, replacer, childInPayload, childInGeneration)
			if !inPayload {
				if array, isArray := transformed.([]any); isArray {
					sortEnvelopeArray(key, array)
				}
			}
			out[key] = transformed
		}
		return out
	case []any:
		out := make([]any, len(typed))
		for i, elem := range typed {
			out[i] = transformCanonicalValue(elem, defaultScopeID, replacer, inPayload, false)
		}
		return out
	default:
		return typed
	}
}

func sortEnvelopeArray(key string, array []any) {
	switch key {
	case "facts", "tombstones":
		sortArrayByFields(array, "kind", "stable_key")
	case "statuses":
		sortArrayByFields(array, "class", "failure_class")
	case "scopes":
		sortArrayByFields(array, "scope_id")
	}
}

func sortArrayByFields(array []any, fields ...string) {
	if len(array) < 2 {
		return
	}
	keys := make([][]string, len(array))
	for i, element := range array {
		row := make([]string, len(fields))
		if obj, ok := element.(map[string]any); ok {
			for f, field := range fields {
				row[f], _ = obj[field].(string)
			}
		}
		keys[i] = row
	}
	tiebreak := make([]string, len(array))
	tiebreakReady := make([]bool, len(array))
	tiebreakFor := func(i int) string {
		if !tiebreakReady[i] {
			if encoded, err := marshalCanonicalIndent(array[i]); err == nil {
				tiebreak[i] = string(encoded)
			}
			tiebreakReady[i] = true
		}
		return tiebreak[i]
	}

	order := make([]int, len(array))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		ia, ib := order[a], order[b]
		for f := range fields {
			if keys[ia][f] != keys[ib][f] {
				return keys[ia][f] < keys[ib][f]
			}
		}
		return tiebreakFor(ia) < tiebreakFor(ib)
	})
	sorted := make([]any, len(array))
	for i, j := range order {
		sorted[i] = array[j]
	}
	copy(array, sorted)
}

func marshalCanonicalIndent(value any) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", canonicalIndent)
	if err := encoder.Encode(value); err != nil {
		return nil, fmt.Errorf("marshal canonical producer fixture: %w", err)
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
