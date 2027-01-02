// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package registry defines the static community extension index document
// (`eshu.dev/community-extension-index/v1alpha1`), its strict YAML decoder,
// publisher namespace checks, and offline metadata verifier.
//
// Index membership is discovery-only metadata and never grants runtime trust,
// installation, or activation; those policy decisions stay in Eshu core.
// Callers that want to forbid core-owned fact kinds from being claimed by
// community extensions pass Options{ReservedFactKinds: ...} to
// ValidateWithOptions. Entries published by "eshu-hq" on the "first-party"
// lifecycle channel bypass namespace, ReservedFactKinds, and cross-first-party
// uniqueness checks for canonical fact kinds; all other entries remain strictly
// bound to collision-resistant vendor namespaces and unique fact-kind claims.
package registry
