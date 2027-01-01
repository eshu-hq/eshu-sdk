// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package registry

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"
)

// MaxIndexBytes bounds the size of one community extension index YAML document
// decoded by DecodeIndex so oversized files cannot exhaust memory.
const MaxIndexBytes = 4 << 20

// ErrDecode wraps every failure to decode a community extension index document.
var ErrDecode = errors.New("decode community extension index")

// DecodeIndex strictly decodes one YAML community extension index document.
// Empty or null inputs, oversized documents, unknown fields, and trailing YAML
// documents are rejected. Call Validate or ValidateWithOptions on the returned
// Index to verify metadata semantics.
func DecodeIndex(data []byte) (Index, error) {
	if len(data) > MaxIndexBytes {
		return Index{}, fmt.Errorf("%w: document exceeds %d bytes", ErrDecode, MaxIndexBytes)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return Index{}, fmt.Errorf("%w: empty document", ErrDecode)
	}
	nodeDec := yaml.NewDecoder(bytes.NewReader(data))
	var root yaml.Node
	if err := nodeDec.Decode(&root); err != nil {
		return Index{}, fmt.Errorf("%w: %w", ErrDecode, err)
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 || root.Content[0].Kind != yaml.MappingNode {
		return Index{}, fmt.Errorf("%w: document must be a YAML mapping", ErrDecode)
	}
	var extra yaml.Node
	if err := nodeDec.Decode(&extra); !errors.Is(err, io.EOF) {
		return Index{}, fmt.Errorf("%w: unexpected second yaml document", ErrDecode)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var index Index
	if err := dec.Decode(&index); err != nil {
		return Index{}, fmt.Errorf("%w: %w", ErrDecode, err)
	}
	return index, nil
}
