// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package seed is the shared `collector seed` subcommand: it installs a
// collector's own executable and manifest into a directory so an init container
// can hand them to the component home without a shell.
//
// Collectors each hand-copied this logic into cmd/collector/seed.go (about 200
// lines apiece). The pieces they share live here:
//
//   - ParseArgs reads `--dest DIR [--image-ref REF]` with COLLECTOR_IMAGE_REF as
//     the fallback, and SelectImageRef trims exactly one trailing newline.
//   - ManifestFor and StampImageRef validate the reference against
//     ImageRefPattern and write it into the manifest's one artifact image line
//     byte for byte. The reference is never echoed in an error.
//   - Install copies the executable (0755) and manifest (0644) idempotently
//     through a temp file and an atomic rename.
//   - Run chains the three for a host that wants the whole subcommand.
//
// The manifest cannot hold the digest of the image that carries it, so the
// deployer passes the image it runs as the reference. A collector supplies its
// embedded manifest bytes and os.Executable(); everything else is here.
package seed
