// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package python

import (
	"regexp"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"

	"github.com/eshu-hq/eshu-sdk/parsercontract/toml/bounds"
)

var pep503SeparatorPattern = regexp.MustCompile(`[-_.]+`)

// NormalizePEP503Name normalizes a Python distribution name per PEP 503:
// trims whitespace, lowercases ASCII, and collapses runs of '-', '_', or '.'
// to a single '-'.
func NormalizePEP503Name(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ""
	}
	return pep503SeparatorPattern.ReplaceAllString(strings.ToLower(trimmed), "-")
}

// ExtractPyProjectPackageName decodes one pyproject.toml body and returns its
// PEP 503 normalized project name from [project].name (or [tool.poetry].name
// fallback), or "" when absent, hostile, or unparseable.
func ExtractPyProjectPackageName(source []byte) string {
	if len(source) == 0 {
		return ""
	}
	if err := bounds.CheckBounds(source, bounds.Bounds{Depth: 64, KeyWork: 25_000_000}); err != nil {
		return ""
	}
	var decoded map[string]any
	if err := toml.Unmarshal(source, &decoded); err != nil {
		return ""
	}
	sections, err := parseTOMLSections(source, decoded)
	if err != nil {
		return ""
	}
	_, normalized, ok := extractPyProjectName(sections)
	if !ok {
		return ""
	}
	return normalized
}

type tomlSection struct {
	header string
	values map[string]tomlValue
}

type tomlValue struct {
	stringValue string
	isString    bool
}

func parseTOMLSections(source []byte, decoded map[string]any) ([]*tomlSection, error) {
	root := &tomlSection{header: "", values: map[string]tomlValue{}}
	sections := []*tomlSection{root}
	current := root
	var parser unstable.Parser
	parser.Reset(source)
	var table []string
	for parser.NextExpression() {
		node := parser.Expression()
		switch node.Kind {
		case unstable.Table, unstable.ArrayTable:
			table = nodeKeys(node)
			current = &tomlSection{
				header: strings.Join(table, "."),
				values: map[string]tomlValue{},
			}
			sections = append(sections, current)
		case unstable.KeyValue:
			key := nodeKeys(node)
			if len(key) == 0 {
				continue
			}
			path := append(append([]string(nil), table...), key...)
			value, found := lookupPath(decoded, path)
			if !found {
				continue
			}
			if text, ok := value.(string); ok {
				current.values[strings.Join(key, ".")] = tomlValue{
					isString:    true,
					stringValue: text,
				}
			}
		default:
			continue
		}
	}
	return sections, parser.Error()
}

func nodeKeys(node *unstable.Node) []string {
	keys := make([]string, 0, 4)
	iterator := node.Key()
	for iterator.Next() {
		keys = append(keys, string(iterator.Node().Data))
	}
	return keys
}

func lookupPath(document map[string]any, path []string) (any, bool) {
	var current any = document
	for _, part := range path {
		table, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = table[part]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func extractPyProjectName(sections []*tomlSection) (string, string, bool) {
	var poetryRaw string
	for _, section := range sections {
		switch section.header {
		case "project":
			if raw := tomlStringField(section, "name"); raw != "" {
				if normalized := NormalizePEP503Name(raw); normalized != "" {
					return raw, normalized, true
				}
			}
		case "tool.poetry":
			if poetryRaw == "" {
				poetryRaw = tomlStringField(section, "name")
			}
		}
	}
	if poetryRaw != "" {
		if normalized := NormalizePEP503Name(poetryRaw); normalized != "" {
			return poetryRaw, normalized, true
		}
	}
	return "", "", false
}

func tomlStringField(section *tomlSection, key string) string {
	value, ok := section.values[key]
	if !ok || !value.isString {
		return ""
	}
	return strings.TrimSpace(value.stringValue)
}
