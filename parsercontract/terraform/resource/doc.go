// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package resource provides static Terraform resource and data-source type
// classification (ClassifyResourceService, ClassifyResourceCategory) shared
// between eshu-parser (HCL parser) and Eshu core relationship extractors so
// both classify every Terraform resource type identically.
//
// Provider schema loading (LoadProviderSchema, InferIdentityKeys,
// EmbeddedSchemasFS, and schemas/*.json.gz) stays in Eshu core
// internal/terraformschema.
package resource
