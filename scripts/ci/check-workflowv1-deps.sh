#!/usr/bin/env bash
# Dependency guard for the workflowv1 module (ADR-0005).
#
# Fails when the module's dependency closure contains Eshu core, eshu-workflow
# or any companion service module, any sibling eshu-sdk module, a tree-sitter
# or HCL parser, a storage/runtime client, or any non-stdlib package outside
# the positive allowlist (the module itself only: workflowv1 is stdlib-only).
#
# Usage: bash scripts/ci/check-workflowv1-deps.sh <module-dir> [--test-deps]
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

  # Named rules first, so a failure names the exact term it violated.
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
    github.com/eshu-hq/eshu-workflow*)
      printf 'FAIL: %s (eshu-workflow service module)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/eshu-hq/eshu-api*|github.com/eshu-hq/eshu-mcp*|github.com/eshu-hq/eshu-cli*|github.com/eshu-hq/eshu-parser*|github.com/eshu-hq/eshu-webhook*|github.com/eshu-hq/eshu-extension-host*|github.com/eshu-hq/eshu-scanner-worker*)
      printf 'FAIL: %s (companion service module)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/eshu-hq/eshu-sdk/apicontract*|github.com/eshu-hq/eshu-sdk/collector|github.com/eshu-hq/eshu-sdk/collector/*|github.com/eshu-hq/eshu-sdk/collectorpack|github.com/eshu-hq/eshu-sdk/collectorpack/*|github.com/eshu-hq/eshu-sdk/factschema*|github.com/eshu-hq/eshu-sdk/otel*|github.com/eshu-hq/eshu-sdk/parsercontract*|github.com/eshu-hq/eshu-sdk/runtimecontract*|github.com/eshu-hq/eshu-sdk/terraformschema*|github.com/eshu-hq/eshu-sdk/wirecontract*)
      printf 'FAIL: %s (sibling eshu-sdk module)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    *tree-sitter*)
      printf 'FAIL: %s (tree-sitter parser)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/hashicorp/hcl*|*/hcl/*|github.com/zclconf/go-cty*)
      printf 'FAIL: %s (HCL parser)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/jackc/pgx*|github.com/neo4j/*|github.com/prometheus/*|go.opentelemetry.io/otel*)
      printf 'FAIL: %s (storage/runtime client library)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
  esac

  # Standard library: first path element carries no dot.
  case "${path%%/*}" in
    *.*) ;;
    *) continue ;;
  esac

  # Positive allowlist for everything else: the module's own packages only.
  case "$path" in
    "$MODULE_PATH"|"$MODULE_PATH"/*|"$MODULE_PATH"_test|"$MODULE_PATH".test) continue ;;
  esac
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
printf 'PASS: %s dependency closure is stdlib + own packages only (%d paths checked%s)\n' \
  "$MODULE_PATH" "$checked" "${MODE:+, test deps included}"
