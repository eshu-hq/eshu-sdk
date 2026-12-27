// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package bundle

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Document is the slimmed on-disk shape of one `terraform providers schema
// -json` document. Struct fields are declared in JSON-key order so the
// encoder emits sorted keys; map keys are always sorted by encoding/json.
type Document struct {
	FormatVersion   string              `json:"format_version"`
	ProviderSchemas map[string]Provider `json:"provider_schemas"`
}

// Provider keeps only the resource and data-source schema maps. Both are
// always emitted (as {} when empty) so readers can tell "no resources" from a
// truncated document.
type Provider struct {
	DataSourceSchemas map[string]Schema `json:"data_source_schemas"`
	ResourceSchemas   map[string]Schema `json:"resource_schemas"`
}

// Schema wraps the root block of one resource or data source.
type Schema struct {
	Block Block `json:"block"`
}

// Block is a configuration block: its attributes and nested block types.
type Block struct {
	Attributes map[string]Attribute `json:"attributes,omitempty"`
	BlockTypes map[string]BlockType `json:"block_types,omitempty"`
}

// BlockType is a nested block with its nesting mode.
type BlockType struct {
	Block       Block  `json:"block"`
	NestingMode string `json:"nesting_mode,omitempty"`
}

// Attribute keeps the type expression (or nested_type) and the two
// redaction flags. False flags are omitted.
type Attribute struct {
	NestedType *NestedType `json:"nested_type,omitempty"`
	Sensitive  bool        `json:"sensitive,omitempty"`
	Type       any         `json:"type,omitempty"`
	WriteOnly  bool        `json:"write_only,omitempty"`
}

// NestedType is a protocol-6 nested attribute type.
type NestedType struct {
	Attributes  map[string]Attribute `json:"attributes,omitempty"`
	NestingMode string               `json:"nesting_mode,omitempty"`
}

// Decode reads exactly one JSON document from r into a Document. Trailing
// non-whitespace data is an error, as is a document with no provider schemas.
func Decode(r io.Reader) (*Document, error) {
	dec := json.NewDecoder(r)
	var doc Document
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("decode schema json: %w", err)
	}
	if err := expectEOF(dec); err != nil {
		return nil, err
	}
	if len(doc.ProviderSchemas) == 0 {
		return nil, ErrNoProviderSchemas
	}
	return &doc, nil
}

// ErrNoProviderSchemas reports a schema document whose provider_schemas map is
// missing or empty.
var ErrNoProviderSchemas = errors.New("schema document has no provider_schemas")

func expectEOF(dec *json.Decoder) error {
	var extra json.RawMessage
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("decode schema json: trailing data after document")
		}
		return fmt.Errorf("decode schema json: trailing data: %w", err)
	}
	return nil
}

// Marshal encodes doc as compact JSON with sorted keys and no HTML escaping.
func Marshal(doc *Document) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("encode slim schema: %w", err)
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}
