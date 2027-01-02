// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package conformance

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/eshu-hq/eshu-sdk/collectorpack"
	"github.com/eshu-hq/eshu-sdk/factschema"
	"gopkg.in/yaml.v3"
)

// checkSchemaValidation proves every valid pack satisfies the published JSON
// Schema and Validate, has a stable digest equal across YAML and JSON
// spellings, and targets only factschema kinds; and that every invalid pack
// is rejected by Decode.
func checkSchemaValidation(run *loadedRun) (string, error) {
	validator, err := compileSchema(collectorpack.Schema())
	if err != nil {
		return "", fmt.Errorf("compile collector-pack schema: %w", err)
	}
	seen := map[string]struct{}{}
	checked := 0
	for _, rel := range run.corpus.ValidPacks {
		data, path, err := run.readPack(rel)
		if err != nil {
			return "", err
		}
		if _, dup := seen[path]; dup {
			continue
		}
		seen[path] = struct{}{}
		if err := checkValidPack(validator, rel, data); err != nil {
			return "", err
		}
		checked++
	}
	if checked == 0 {
		return "", errors.New("schema-validation has zero packs to decode")
	}
	invalid := append([]namedDoc(nil), run.invalidPackBytes...)
	for _, rel := range run.corpus.InvalidPacks {
		data, err := readLocalFile(run.resolvePath(rel))
		if err != nil {
			return "", fmt.Errorf("read invalid pack %s: %w", rel, err)
		}
		invalid = append(invalid, namedDoc{name: rel, data: data})
	}
	if len(invalid) == 0 {
		return "", errors.New("schema-validation rejected zero invalid packs")
	}
	schemaRejected := 0
	for _, doc := range invalid {
		if _, err := collectorpack.Decode(doc.data); err == nil {
			return "", fmt.Errorf("invalid pack %s decoded successfully, want rejection", doc.name)
		}
		if value, err := documentValue(doc.data); err != nil || len(validator.validate(value)) > 0 {
			schemaRejected++
		}
	}
	return fmt.Sprintf("validated %d pack(s); rejected %d invalid pack(s) (%d also rejected by JSON Schema)",
		checked, len(invalid), schemaRejected), nil
}

func checkValidPack(validator *schemaValidator, rel string, data []byte) error {
	value, err := documentValue(data)
	if err != nil {
		return fmt.Errorf("%s: %w", rel, err)
	}
	if violations := validator.validate(value); len(violations) > 0 {
		return fmt.Errorf("%s: JSON Schema violations: %s", rel, strings.Join(violations, "; "))
	}
	pack, err := collectorpack.Decode(data)
	if err != nil {
		return fmt.Errorf("%s: %w", rel, err)
	}
	if err := pack.Validate(); err != nil {
		return fmt.Errorf("%s: Validate() = %w", rel, err)
	}
	first, err := pack.Digest()
	if err != nil {
		return fmt.Errorf("%s: Digest() = %w", rel, err)
	}
	if second, _ := pack.Digest(); second != first {
		return fmt.Errorf("%s: Digest() is not stable", rel)
	}
	jsonDoc, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("%s: re-encode as JSON: %w", rel, err)
	}
	structDoc, err := json.Marshal(pack)
	if err != nil {
		return fmt.Errorf("%s: marshal decoded pack: %w", rel, err)
	}
	for label, doc := range map[string][]byte{"JSON re-encoding": jsonDoc, "decoded struct": structDoc} {
		again, err := collectorpack.Decode(doc)
		if err != nil {
			return fmt.Errorf("%s: Decode(%s) = %w", rel, label, err)
		}
		digest, err := again.Digest()
		if err != nil || digest != first {
			return fmt.Errorf("%s: %s digest %s != %s", rel, label, digest, first)
		}
	}
	for _, m := range pack.Mappings {
		if _, ok := factschema.SchemaBytes(m.Kind); !ok {
			return fmt.Errorf("%s: mapping %s kind %s has no factschema schema", rel, m.ID, m.Kind)
		}
	}
	return nil
}

// documentValue converts a YAML or JSON pack document into a JSON value with
// json.Number preserved, ready for schema validation.
func documentValue(data []byte) (any, error) {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "{") {
		return decodeJSONNumber([]byte(trimmed))
	}
	var generic any
	if err := yaml.Unmarshal(data, &generic); err != nil {
		return nil, fmt.Errorf("unmarshal pack YAML: %w", err)
	}
	encoded, err := json.Marshal(generic)
	if err != nil {
		return nil, fmt.Errorf("marshal pack JSON: %w", err)
	}
	return decodeJSONNumber(encoded)
}

// syntheticInvalidPacks derives rejection probes from a target pack when its
// fixtures list no invalid packs: an unknown field, a literal secret, a limit
// above its hard cap, a wildcard host, an unknown fact kind, and a missing
// required limit.
func syntheticInvalidPacks(target []byte) []namedDoc {
	mutations := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"unknown-field", func(m map[string]any) { m["bogus_field"] = true }},
		{"literal-secret", func(m map[string]any) {
			child(m, "auth")["secret_env"] = "not-an-env-var"
		}},
		{"limit-above-cap", func(m map[string]any) { child(m, "limits")["max_pages"] = 1 << 30 }},
		{"wildcard-host", func(m map[string]any) { child(m, "connection")["allowed_hosts"] = []any{"*.example.com"} }},
		{"unknown-kind", func(m map[string]any) {
			if mappings, ok := m["mappings"].([]any); ok && len(mappings) > 0 {
				if first, ok := mappings[0].(map[string]any); ok {
					first["kind"] = "collector_pack.unknown_kind"
				}
			}
		}},
		{"missing-limit", func(m map[string]any) { delete(child(m, "limits"), "max_facts") }},
	}
	out := make([]namedDoc, 0, len(mutations))
	for _, mu := range mutations {
		var doc map[string]any
		if err := yaml.Unmarshal(target, &doc); err != nil || doc == nil {
			return []namedDoc{{name: "synthetic-garbage", data: []byte("api_version: [")}}
		}
		mu.mutate(doc)
		data, err := json.Marshal(doc)
		if err != nil {
			continue
		}
		out = append(out, namedDoc{name: "synthetic-" + mu.name, data: data})
	}
	return out
}

func child(m map[string]any, key string) map[string]any {
	c, ok := m[key].(map[string]any)
	if !ok {
		c = map[string]any{}
		m[key] = c
	}
	return c
}
