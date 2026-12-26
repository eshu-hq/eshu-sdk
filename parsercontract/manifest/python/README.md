# Python Manifest Contract

Pure-Go Python packaging helpers shared between `eshu-parser` and Eshu core
producer/correlation readers.

## Surface

- `NormalizePEP503Name(name string) string`: trims, lowercases, and collapses
  `[-_.]+` runs to `-`.
- `ExtractPyProjectPackageName(source []byte) string`: checks TOML nesting
  and key-lookup bounds via `parsercontract/toml/bounds`, unmarshals with
  `github.com/pelletier/go-toml/v2`, and returns the PEP 503 normalized
  `[project].name` (or `[tool.poetry].name` fallback).
- `StripTrailingPipOptions(line string) string` and
  `SanitizePipRequirementSpecifier(raw string) string`: strip trailing pip
  per-requirement options (`--hash`, `--global-option`, `--install-option`,
  `--config-settings`, `--no-binary`, `--only-binary`, `-C`) while respecting
  quoted marker literals.
