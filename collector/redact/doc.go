// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package redact constructs deterministic keyed redaction markers and
// non-keyed SHA-256 fingerprints for collector fact payloads without retaining
// raw secret material.
//
// Key, Value, and Prefix share exact Go type and constant identity with
// github.com/eshu-hq/eshu-sdk/collector/marker via type aliases, so a Key or
// Value created in either package passes directly across boundaries without
// conversion. String, Bytes, and NewKey delegate directly to collector/marker;
// Scalar adds safe scalar-to-bytes encoding that fails closed on unsupported
// composite types; IsRedactedValue detects the JSON round-trip map shape of a
// Value without misclassifying bare fingerprint strings.
//
// Fingerprint and FingerprintJoined compute prefixed "sha256:<hex>" digests
// for opaque correlation fields where keyed HMAC markers are not required.
//
// This package imports only the Go standard library and
// github.com/eshu-hq/eshu-sdk/collector/marker.
package redact
