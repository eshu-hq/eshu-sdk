// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package componentgrant provides read-only producer-grant evaluation and
// component manifest validation for out-of-tree collectors that emit
// core-owned (governed) fact kinds under a host-issued producer grant.
//
// The package reads grants from <home>/registry.json without ever writing
// registry state, validates a component Manifest against live grants, and
// re-checks every emitted fact before it is acked. The governed-kind set is
// always a caller-supplied parameter (see DocumentationGovernedKinds for the
// documentation collectors' set); an empty governed set fails closed. Core
// remains the authority on grants: this package only mirrors its decisions
// so a satellite denies locally what the host would deny anyway.
//
// The package depends on the standard library plus the root collector
// module only. In particular it never imports the factschema or otel SDK
// modules, golang.org/x/mod, or Eshu core internals; version-shape checks
// use the same dependency-free semver pattern as collector/conformance.
package componentgrant
