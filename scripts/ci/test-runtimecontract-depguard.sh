#!/usr/bin/env bash
# Seeded RED/GREEN test for the runtimecontract dependency guard
# (eshu-sdk#143, AC2). Exercises the real
# scripts/ci/check-runtimecontract-deps.sh:
#
#   GREEN  the real module passes, production and test closures
#   RED 1  a seeded import of a stub core parser package fails, named
#   RED 2  a seeded import of a stub tree-sitter package fails, named
#   TRAP   a module whose only "collector" path is its own
#          status/collector package passes (the guard scopes the word
#          to core/external paths, never bare substrings)
#   USAGE  a missing module dir exits 2
#
# Stubs are local replace targets, so the seeds need no network.
#
# Run: bash scripts/ci/test-runtimecontract-depguard.sh

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SCRIPT="$ROOT/scripts/ci/check-runtimecontract-deps.sh"
MODULE="$ROOT/runtimecontract"
GO_DIRECTIVE="$(sed -nE 's/^go[[:space:]]+//p' "$MODULE/go.mod" | head -n 1)"
failures=0

fail() { printf 'FAIL: %s\n' "$*" >&2; failures=$((failures + 1)); }
pass() { printf 'PASS: %s\n' "$*"; }

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

# --- GREEN: the real module, both closures. ---
if bash "$SCRIPT" "$MODULE" >/dev/null; then
  pass "GREEN production closure of the real module passes"
else
  fail "GREEN production closure of the real module should pass"
fi
if bash "$SCRIPT" "$MODULE" --test-deps >/dev/null; then
  pass "GREEN test closure of the real module passes"
else
  fail "GREEN test closure of the real module should pass"
fi

# seed_module <stub-module-path> <stub-pkg-dir> <stub-pkg-name> <import-path>
# Copies the real module, adds a seed package importing the stub, and
# expects the guard to fail naming the import path.
seed_module() {
  local stub_module="$1" stub_pkg_dir="$2" stub_pkg_name="$3" import_path="$4" label="$5"
  local dir="$WORK/seed-$label"
  mkdir -p "$dir/module" "$dir/stub/$stub_pkg_dir"
  cp -R "$MODULE/." "$dir/module/"
  printf 'module %s\n\ngo %s\n' "$stub_module" "$GO_DIRECTIVE" > "$dir/stub/go.mod"
  printf 'package %s\n\n// Seeded forbidden package.\nconst Seeded = true\n' \
    "$stub_pkg_name" > "$dir/stub/$stub_pkg_dir/seed.go"
  mkdir -p "$dir/module/seeddep"
  cat > "$dir/module/seeddep/seed.go" <<EOF
// Package seeddep exists only to seed a forbidden import.
package seeddep

import _ "$import_path"
EOF
  printf '\nrequire %s v0.0.0\n\nreplace %s => ../stub\n' "$stub_module" "$stub_module" \
    >> "$dir/module/go.mod"
  local out="$WORK/seed-$label.out"
  if bash "$SCRIPT" "$dir/module" >"$out" 2>&1; then
    fail "RED $label: guard should reject the seeded $import_path import"
  elif grep -qF "$import_path" "$out"; then
    pass "RED $label: guard rejects and names $import_path"
  else
    fail "RED $label: guard failed without naming $import_path (see $out)"
  fi
}

# --- RED 1: core parser import via a local stub of the core module. ---
seed_module "github.com/eshu-hq/eshu/go" "internal/parser" "parser" \
  "github.com/eshu-hq/eshu/go/internal/parser" "core-parser"

# --- RED 2: tree-sitter import via a local stub. ---
seed_module "github.com/tree-sitter/go-tree-sitter" "." "treesitter" \
  "github.com/tree-sitter/go-tree-sitter" "tree-sitter"

# --- TRAP: own status/collector package must pass. ---
trap_dir="$WORK/trap/module"
mkdir -p "$trap_dir/status/collector"
cat > "$trap_dir/go.mod" <<EOF
module github.com/eshu-hq/eshu-sdk/runtimecontract

go $GO_DIRECTIVE
EOF
cat > "$trap_dir/doc.go" <<'EOF'
// Package runtimecontract is a seeded trap module.
package runtimecontract

import _ "github.com/eshu-hq/eshu-sdk/runtimecontract/status/collector"
EOF
cat > "$trap_dir/status/collector/collector.go" <<'EOF'
// Package collector holds status collector snapshots (no relation to
// ingestion collectors).
package collector
EOF
if bash "$SCRIPT" "$trap_dir" >/dev/null; then
  pass "TRAP own status/collector package passes (word is scoped)"
else
  fail "TRAP own status/collector package should pass"
fi

# --- USAGE: missing dir exits 2. ---
set +e
bash "$SCRIPT" "$WORK/does-not-exist" >/dev/null 2>&1
code=$?
set -e
if [ "$code" -eq 2 ]; then
  pass "USAGE missing module dir exits 2"
else
  fail "USAGE missing module dir exited $code, want 2"
fi

if [ "$failures" -gt 0 ]; then
  printf '%d depguard assertion(s) failed\n' "$failures" >&2
  exit 1
fi
printf 'runtimecontract depguard: all assertions green\n'
