// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package schema

import _ "embed"

//go:embed reducer-request-v1alpha1.schema.json
var request []byte

//go:embed reducer-sdk-v1alpha1.schema.json
var sdk []byte

//go:embed reducer-component-package-v1alpha1.schema.json
var componentPackage []byte

// Request returns the reducer-sdk/v1alpha1 request JSON Schema. The returned
// slice is a copy; callers may modify it.
func Request() []byte { return append([]byte(nil), request...) }

// SDK returns the reducer-sdk/v1alpha1 stream frame JSON Schema: the node,
// edge, and finding intent frames, the status frame, and the terminal frame.
// The returned slice is a copy; callers may modify it.
func SDK() []byte { return append([]byte(nil), sdk...) }

// ComponentPackage returns the JSON Schema for a ComponentPackage manifest
// with componentType reducer. The returned slice is a copy; callers may
// modify it.
func ComponentPackage() []byte { return append([]byte(nil), componentPackage...) }
