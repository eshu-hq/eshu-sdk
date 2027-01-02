#!/usr/bin/env bash
# Dependency guard for the collectorpack module.
#
# Fails when the module's dependency closure contains Eshu core, any companion
# service module, unrelated sibling eshu-sdk modules, a tree-sitter or HCL
# parser, a storage/runtime client, or any non-stdlib package outside the
# positive allowlist. Allowed siblings are the exact module path
# github.com/eshu-hq/eshu-sdk/collector or a collector/ subpackage, and the
# exact module path github.com/eshu-hq/eshu-sdk/factschema or a factschema/
# subpackage. A collector* prefix glob is never used: that would also admit
# this module and any future collector-named sibling such as collector-extra.
# gopkg.in/yaml.v3 is the only third-party package on the allowlist.
#
# Usage: bash scripts/ci/check-collectorpack-deps.sh [<module-dir>] [--test-deps]
# With no module-dir, the repository collectorpack/ tree is checked.
# Exit: 0 clean, 1 forbidden or unlisted dependency, 2 usage error.

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

if [ $# -gt 2 ]; then
  printf 'usage: %s [<module-dir>] [--test-deps]\n' "$0" >&2
  exit 2
fi

MODULE_DIR="$ROOT/collectorpack"
MODE=""
if [ $# -eq 1 ]; then
  if [ "$1" = "--test-deps" ]; then
    MODE="--test-deps"
  else
    MODULE_DIR="$1"
  fi
elif [ $# -eq 2 ]; then
  MODULE_DIR="$1"
  MODE="$2"
fi
if [ -n "$MODE" ] && [ "$MODE" != "--test-deps" ]; then
  printf 'usage: %s [<module-dir>] [--test-deps]\n' "$0" >&2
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

# allowed_sdk reports whether path is this module, collector, or factschema
# (exact path or slash-separated subpackage). Prefix globs are not used.
allowed_sdk() {
  local path="$1" root
  for root in "$MODULE_PATH" \
    github.com/eshu-hq/eshu-sdk/collector \
    github.com/eshu-hq/eshu-sdk/factschema; do
    if [ "$path" = "$root" ] || [[ "$path" == "$root"/* ]]; then
      return 0
    fi
  done
  case "$path" in
    "$MODULE_PATH"_test|"$MODULE_PATH".test) return 0 ;;
  esac
  return 1
}

failures=0
checked=0
while IFS= read -r path; do
  [ -n "$path" ] || continue
  path="${path%% [*}"
  checked=$((checked + 1))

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
    github.com/eshu-hq/eshu-api*|github.com/eshu-hq/eshu-mcp*|github.com/eshu-hq/eshu-workflow*|github.com/eshu-hq/eshu-cli*|github.com/eshu-hq/eshu-parser*|github.com/eshu-hq/eshu-webhook*|github.com/eshu-hq/eshu-extension-host*|github.com/eshu-hq/eshu-scanner-worker*)
      printf 'FAIL: %s (companion service module)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
  esac

  if allowed_sdk "$path"; then
    continue
  fi

  case "$path" in
    github.com/eshu-hq/eshu-sdk/*)
      printf 'FAIL: %s (unrelated sibling eshu-sdk module)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    *tree-sitter*)
      printf 'FAIL: %s (tree-sitter parser)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/hashicorp/hcl*|*/hcl/*|github.com/zclconf/go-cty*)
      printf 'FAIL: %s (HCL parser)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
    github.com/jackc/pgx*|github.com/neo4j/*|github.com/prometheus/*|go.opentelemetry.io/otel*)
      printf 'FAIL: %s (storage/runtime client library)\n' "$path" >&2; failures=$((failures + 1)); continue ;;
  esac

  case "${path%%/*}" in
    *.*) ;;
    *) continue ;;
  esac

  case "$path" in
    gopkg.in/yaml.v3) continue ;;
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
printf 'PASS: %s dependency closure is stdlib + collector + factschema + yaml.v3 + own packages only (%d paths checked%s)\n' \
  "$MODULE_PATH" "$checked" "${MODE:+, test deps included}"
