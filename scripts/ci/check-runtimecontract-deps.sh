#!/usr/bin/env bash
# Dependency guard for the runtimecontract module (eshu-sdk#143, AC2).
#
# Fails when the module's dependency closure contains Eshu core, a
# tree-sitter or HCL parser, an ingestion collector / reducer /
# projector / storage / queue package, or any non-stdlib package outside
# the positive allowlist (the module itself, the OpenTelemetry API, and
# the OTEL API's own transitives; test dependencies additionally allow
# testify and its YAML helper).
#
# The words collector/parser/reducer are matched only as core/external
# import-path prefixes, never as bare substrings: this module owns the
# legitimate package runtimecontract/status/collector (status collector
# snapshots), which must pass.
#
# Usage: bash scripts/ci/check-runtimecontract-deps.sh <module-dir> [--test-deps]
# Exit: 0 clean, 1 forbidden or unlisted dependency, 2 usage error.

set -euo pipefail

if [ $# -lt 1 ] || [ $# -gt 2 ]; then
  printf 'usage: %s <module-dir> [--test-deps]\n' "$0" >&2
  exit 2
fi
MODULE_DIR="$1"
MODE="${2:-}"
if [ -n "$MODE" ] && [ "$MODE" != "--test-deps" ]; then
  printf 'usage: %s <module-dir> [--test-deps]\n' "$0" >&2
  exit 2
fi
if [ ! -d "$MODULE_DIR" ] || [ ! -f "$MODULE_DIR/go.mod" ]; then
  printf 'module dir %s missing or has no go.mod\n' "$MODULE_DIR" >&2
  exit 2
fi

# The module's own import path, from its go.mod (never assumed).
MODULE_PATH="$(sed -nE 's/^module[[:space:]]+//p' "$MODULE_DIR/go.mod" | head -n 1)"
if [ -z "$MODULE_PATH" ]; then
  printf 'no module line in %s/go.mod\n' "$MODULE_DIR" >&2
  exit 2
fi

if [ "$MODE" = "--test-deps" ]; then
  DEPS="$(cd "$MODULE_DIR" && GOWORK=off go list -deps -test -f '{{.ImportPath}}' ./...)"
else
  DEPS="$(cd "$MODULE_DIR" && GOWORK=off go list -deps -f '{{.ImportPath}}' ./...)"
fi

failures=0
checked=0
while IFS= read -r path; do
  [ -n "$path" ] || continue
  # go list -test emits synthetic test-main packages as
  # "example.com/mod_test [example.com/mod.test]"; keep the left side.
  path="${path%% [*}"
  checked=$((checked + 1))

  # Named AC2 rules first, so a failure names the term it violated.
  case "$path" in
    github.com/eshu-hq/eshu/go/internal/parser*)
      printf 'FAIL: %s (core parser package)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/eshu-hq/eshu/go/internal/collector*)
      printf 'FAIL: %s (core ingestion collector package)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/eshu-hq/eshu/go/internal/reducer*)
      printf 'FAIL: %s (core reducer package)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/eshu-hq/eshu/go/internal/projector*)
      printf 'FAIL: %s (core projector package)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/eshu-hq/eshu/go/internal/storage*)
      printf 'FAIL: %s (core storage package)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/eshu-hq/eshu/go/internal/queue*)
      printf 'FAIL: %s (core queue package)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/eshu-hq/eshu/*)
      printf 'FAIL: %s (Eshu core module)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    *tree-sitter*)
      printf 'FAIL: %s (tree-sitter parser)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/hashicorp/hcl*|*/hcl/*|github.com/zclconf/go-cty*)
      printf 'FAIL: %s (HCL parser)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/jackc/pgx*|github.com/neo4j/*|github.com/prometheus/*)
      printf 'FAIL: %s (storage/runtime client library)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    go.opentelemetry.io/otel/sdk*|go.opentelemetry.io/otel/exporters/*)
      printf 'FAIL: %s (OpenTelemetry SDK/exporter; API only)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
  esac

  # Standard library: first path element carries no dot (also covers
  # vendor/golang.org/... inside the standard library).
  case "${path%%/*}" in
    *.*) ;;
    *) continue ;;
  esac

  # Positive allowlist for everything else.
  case "$path" in
    "$MODULE_PATH"|"$MODULE_PATH"/*|"$MODULE_PATH"_test*|"$MODULE_PATH".test) continue ;;
    go.opentelemetry.io/otel|go.opentelemetry.io/otel/*) continue ;;
    github.com/cespare/xxhash/*|github.com/go-logr/*) continue ;;
  esac
  if [ "$MODE" = "--test-deps" ]; then
    case "$path" in
      github.com/stretchr/testify/*|go.yaml.in/yaml/*) continue ;;
    esac
  fi
  printf 'FAIL: %s (not on the dependency allowlist)\n' "$path" >&2
  failures=$((failures + 1))
done <<EOF
$DEPS
EOF

if [ "$checked" -eq 0 ]; then
  printf 'no dependencies listed for %s; refusing to pass an empty closure\n' "$MODULE_DIR" >&2
  exit 1
fi
if [ "$failures" -gt 0 ]; then
  printf '%d forbidden/unlisted dep(s) in %s%s\n' "$failures" "$MODULE_DIR" "${MODE:+ ($MODE)}" >&2
  exit 1
fi
printf 'PASS: %s dependency closure is zero-parser (%d paths checked%s)\n' \
  "$MODULE_PATH" "$checked" "${MODE:+, test deps included}"
