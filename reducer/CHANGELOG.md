# Changelog

All notable changes to the `reducer` module are recorded here. The module is an
alpha `v0.x` line: `reducer-sdk/v1alpha1` is a proposed contract, and a `v0`
tag does not mean a core host has accepted it. The first tag is
`reducer/v0.1.0`, cut through the release workflow after this entry merges.
Tag publication and consumer acceptance are separate states; check Git tags
and the Go proxy for current availability.

## [Unreleased]

## [0.1.0] - 2027-01-01

- Added the `reducer-sdk/v1alpha1` request, intent, status, and telemetry types.
- Added `reducer/stream` (NDJSON `Run`, `Emitter`, `Read`).
- Added `reducer/schema` with the request, frame, and component-package JSON
  Schemas.
- Added `reducer/conformance` (`Run`, `SchemaVersion`
  `eshu.extension.conformance.v1`).
