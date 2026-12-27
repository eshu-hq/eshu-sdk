// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package bundle

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"sort"
)

// Counts are the invariants the slimmer must preserve between the raw and
// slimmed documents.
type Counts struct {
	Resources   int
	DataSources int
	Sensitive   int
	WriteOnly   int
}

// Result is the outcome of slimming one raw provider schema document.
type Result struct {
	// ProviderKey is the single provider_schemas key, verbatim.
	ProviderKey string
	// FormatVersion is the document's format_version.
	FormatVersion string
	// JSON is the slimmed, compact, sorted-key document.
	JSON []byte
	// Counts were measured on the slimmed document and proven equal to the
	// independent raw-document counts.
	Counts Counts
}

// Slim reads one raw `terraform providers schema -json` document and returns
// the slimmed form. It keeps format_version and, per provider, the resource
// and data-source schemas with each block's attributes (type, nested_type,
// sensitive, write_only) and block_types (nesting_mode, block). Everything
// else is dropped. The raw document must carry exactly one provider.
//
// Slim fails closed when the slimmed resource, data-source, sensitive or
// write-only counts differ from counts taken on the raw document by an
// independent generic walk, so a schema shape the typed decoder does not
// understand cannot silently lose a redaction flag.
func Slim(r io.Reader) (*Result, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read raw schema: %w", err)
	}
	doc, err := Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	if len(doc.ProviderSchemas) != 1 {
		keys := make([]string, 0, len(doc.ProviderSchemas))
		for k := range doc.ProviderSchemas {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		return nil, fmt.Errorf("raw schema must carry exactly one provider, found %d: %v", len(keys), keys)
	}
	var key string
	for k, p := range doc.ProviderSchemas {
		key = k
		if p.ResourceSchemas == nil {
			p.ResourceSchemas = map[string]Schema{}
		}
		if p.DataSourceSchemas == nil {
			p.DataSourceSchemas = map[string]Schema{}
		}
		doc.ProviderSchemas[k] = p
	}

	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return nil, fmt.Errorf("decode raw schema generically: %w", err)
	}
	rawCounts, err := countRaw(generic)
	if err != nil {
		return nil, err
	}
	slimCounts := countDocument(doc)
	if err := compareCounts(rawCounts, slimCounts); err != nil {
		return nil, err
	}
	out, err := Marshal(doc)
	if err != nil {
		return nil, err
	}
	return &Result{ProviderKey: key, FormatVersion: doc.FormatVersion, JSON: out, Counts: slimCounts}, nil
}

func compareCounts(raw, slim Counts) error {
	if raw != slim {
		return fmt.Errorf("slimmed counts %+v differ from raw counts %+v", slim, raw)
	}
	return nil
}

// countDocument counts resources, data sources and redaction flags on a typed
// document.
func countDocument(doc *Document) Counts {
	var c Counts
	for _, p := range doc.ProviderSchemas {
		c.Resources += len(p.ResourceSchemas)
		c.DataSources += len(p.DataSourceSchemas)
		for _, s := range p.ResourceSchemas {
			countBlock(&c, s.Block)
		}
		for _, s := range p.DataSourceSchemas {
			countBlock(&c, s.Block)
		}
	}
	return c
}

func countBlock(c *Counts, b Block) {
	for _, a := range b.Attributes {
		countAttribute(c, a)
	}
	for _, bt := range b.BlockTypes {
		countBlock(c, bt.Block)
	}
}

func countAttribute(c *Counts, a Attribute) {
	if a.Sensitive {
		c.Sensitive++
	}
	if a.WriteOnly {
		c.WriteOnly++
	}
	if a.NestedType != nil {
		for _, n := range a.NestedType.Attributes {
			countAttribute(c, n)
		}
	}
}

// countRaw counts on the raw document without the typed decoder: every
// object anywhere under a resource or data-source schema whose "sensitive" or
// "write_only" member is boolean true counts once.
func countRaw(doc any) (Counts, error) {
	var c Counts
	root, ok := doc.(map[string]any)
	if !ok {
		return c, fmt.Errorf("raw schema is not a JSON object")
	}
	providers, _ := root["provider_schemas"].(map[string]any)
	for _, pv := range providers {
		p, _ := pv.(map[string]any)
		for _, section := range []string{"resource_schemas", "data_source_schemas"} {
			schemas, _ := p[section].(map[string]any)
			if section == "resource_schemas" {
				c.Resources += len(schemas)
			} else {
				c.DataSources += len(schemas)
			}
			for _, s := range schemas {
				walkRawFlags(&c, s)
			}
		}
	}
	return c, nil
}

func walkRawFlags(c *Counts, v any) {
	switch node := v.(type) {
	case map[string]any:
		if b, ok := node["sensitive"].(bool); ok && b {
			c.Sensitive++
		}
		if b, ok := node["write_only"].(bool); ok && b {
			c.WriteOnly++
		}
		for _, child := range node {
			walkRawFlags(c, child)
		}
	case []any:
		for _, child := range node {
			walkRawFlags(c, child)
		}
	}
}

// EncodeGzip compresses payload with Go's compress/gzip at BestCompression and
// an empty header (no name, zero mtime), so the bytes depend only on the
// payload and the Go version, never on the host OS or the time of the run.
func EncodeGzip(payload []byte) ([]byte, error) {
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, fmt.Errorf("gzip writer: %w", err)
	}
	if _, err := zw.Write(payload); err != nil {
		return nil, fmt.Errorf("gzip write: %w", err)
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("gzip close: %w", err)
	}
	return buf.Bytes(), nil
}
