// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package terraformschema

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/eshu-hq/eshu-sdk/terraformschema/internal/bundle"
)

// maxDecompressedBytes caps one decompressed schema document. The largest
// slimmed bundle is a fraction of this; a document past it is refused rather
// than read without bound.
const maxDecompressedBytes = 64 << 20

// LoadProviderSchema reads one Terraform provider schema file (plain JSON or
// gzip when the name ends in ".gz") from disk. It returns (nil, nil) when the
// file does not exist or carries no provider schemas, and a wrapped error when
// the file cannot be read, decompressed or decoded.
func LoadProviderSchema(schemaPath string) (*ProviderSchemaInfo, error) {
	if strings.TrimSpace(schemaPath) == "" {
		return nil, nil
	}
	clean := filepath.Clean(schemaPath)
	root, err := os.OpenRoot(filepath.Dir(clean))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read schema %q: %w", schemaPath, err)
	}
	defer func() { _ = root.Close() }()
	data, err := root.ReadFile(filepath.Base(clean))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read schema %q: %w", schemaPath, err)
	}
	return infoFromBytes(data, schemaPath)
}

// LoadProviderSchemaFromFS is LoadProviderSchema over an fs.FS, such as
// EmbeddedSchemasFS(). A nil fsys is an error.
func LoadProviderSchemaFromFS(fsys fs.FS, name string) (*ProviderSchemaInfo, error) {
	if fsys == nil {
		return nil, fmt.Errorf("open schema %q: nil filesystem", name)
	}
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read schema %q: %w", name, err)
	}
	return infoFromBytes(data, name)
}

func infoFromBytes(data []byte, name string) (*ProviderSchemaInfo, error) {
	doc, err := decodeDocument(data, name)
	if errors.Is(err, bundle.ErrNoProviderSchemas) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read schema %q: %w", name, err)
	}
	return buildProviderSchemaInfo(doc), nil
}

// decodeDocument decompresses (for ".gz" names) and decodes one document.
func decodeDocument(data []byte, name string) (*bundle.Document, error) {
	var r io.Reader = bytes.NewReader(data)
	if strings.HasSuffix(path.Base(name), ".gz") {
		zr, err := gzip.NewReader(r)
		if err != nil {
			return nil, fmt.Errorf("decompress gzip schema: %w", err)
		}
		defer func() { _ = zr.Close() }()
		r = zr
	}
	limited := &io.LimitedReader{R: r, N: maxDecompressedBytes + 1}
	doc, err := bundle.Decode(limited)
	if limited.N <= 0 {
		return nil, fmt.Errorf("schema document exceeds %d bytes", maxDecompressedBytes)
	}
	if err != nil {
		return nil, err
	}
	return doc, nil
}

func buildProviderSchemaInfo(doc *bundle.Document) *ProviderSchemaInfo {
	keys := sortedKeys(doc.ProviderSchemas)
	info := &ProviderSchemaInfo{
		ProviderKey:             keys[0],
		ProviderName:            path.Base(keys[0]),
		ProviderKeys:            keys,
		FormatVersion:           cmp.Or(doc.FormatVersion, "unknown"),
		ResourceTypes:           map[string]map[string]AttributeSchema{},
		DataSourceTypes:         map[string]map[string]AttributeSchema{},
		ProviderResourceTypes:   make(map[string]map[string]map[string]AttributeSchema, len(keys)),
		ProviderDataSourceTypes: make(map[string]map[string]map[string]AttributeSchema, len(keys)),
	}
	for _, key := range keys {
		p := doc.ProviderSchemas[key]
		info.ProviderResourceTypes[key] = flattenSchemas(p.ResourceSchemas, info.ResourceTypes)
		info.ProviderDataSourceTypes[key] = flattenSchemas(p.DataSourceSchemas, info.DataSourceTypes)
	}
	return info
}

// flattenSchemas converts one provider's schema map to identity-merged
// attribute maps, also recording a separate copy of each in all.
func flattenSchemas(schemas map[string]bundle.Schema, all map[string]map[string]AttributeSchema) map[string]map[string]AttributeSchema {
	out := make(map[string]map[string]AttributeSchema, len(schemas))
	for typeName, s := range schemas {
		attrs := identityAttributes(convertBlock(s.Block, ""))
		out[typeName] = attrs
		all[typeName] = copyAttributeMap(attrs)
	}
	return out
}
