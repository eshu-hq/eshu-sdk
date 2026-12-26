// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package python provides pure-Go Python manifest helpers shared between
// eshu-parser and Eshu core: PEP 503 package-name normalization
// (NormalizePEP503Name), bounded pyproject.toml project-name extraction
// (ExtractPyProjectPackageName, guarded by parsercontract/toml/bounds before
// go-toml/v2 unmarshaling — the single owner called by both eshu-parser and
// core producer readers), and pip requirement specifier option stripping
// (StripTrailingPipOptions, SanitizePipRequirementSpecifier).
package python
