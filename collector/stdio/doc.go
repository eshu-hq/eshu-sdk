// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package stdio holds the helpers every stdio collector command repeats around
// "read one collector-sdk request from stdin, write one result to stdout".
//
// Five collectors (cloudflare, terraform-state, aws-cloud, gcp-cloud,
// azure-cloud) hand-copied parseSDKStdio and its config accessors. The parts
// that do not depend on a collector's own config shape live here:
//
//   - DecodeRequest reads exactly one JSON value, rejects unknown fields, and
//     rejects a trailing value, with the error text the collectors used.
//   - DecodeReason classifies a DecodeRequest failure into a closed,
//     caller-safe reason string that never echoes decoded input.
//   - RequireProtocol checks protocol_version against an allowed set.
//   - OptionalString, OptionalStringSlice, OptionalNumber, OptionalBool, and
//     OptionalLimits walk a nested config map. An absent key selects the
//     default; a present value of the wrong type fails closed. They accept both
//     float64 (encoding/json into any) and json.Number (the command runner).
//   - FirstLine and TerminalCause shape a terminal failure for the health line:
//     the first failure class of a terminal Result, cut at the first newline.
//
// What stays in each collector: its request struct (the extra fields differ),
// its limits type, and the collect step. collectStdioPlan is collector-specific
// by nature, so it is not hoisted.
package stdio
