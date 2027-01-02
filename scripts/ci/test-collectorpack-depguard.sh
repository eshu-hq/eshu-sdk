#!/usr/bin/env bash
# Seeded RED/GREEN test for the collectorpack dependency guard. Exercises the
# real scripts/ci/check-collectorpack-deps.sh:
#
#   GREEN  the real module passes, production and test closures
#   RED 1  a seeded import reaching a stub core parser package fails, named
#   RED 2  a seeded import of a stub tree-sitter package fails, named
#   RED 3  seeded imports of sibling rulepack, registry, reducer, otel, and
#          runtimecontract modules fail, named (default-deny)
#   RED 4  a seeded import of an unnamed future sibling fails, named
#   RED 5  a seeded import of collector-extra fails, named (proves the
#          collector allowlist is exact-or-subpath, never a collector* glob)
#   RED 6  a seeded import of a non-allowlisted package fails, named
#   USAGE  a missing module dir exits 2
#
# Stubs are local replace targets, so the seeds need no network.
#
# Run: bash scripts/ci/test-collectorpack-depguard.sh

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SCRIPT="$ROOT/scripts/ci/check-collectorpack-deps.sh"
MODULE="$ROOT/collectorpack"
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
if bash "$SCRIPT" >/dev/null; then
  pass "GREEN default module dir (no args) passes"
else
  fail "GREEN default module dir (no args) should pass"
fi

expect_guard_fail() {
  local label="$1" module_dir="$2" expected_hit="$3" expected_hit_2="${4:-}"
  local out="$WORK/seed-$label.out"
  local rc=0
  bash "$SCRIPT" "$module_dir" >"$out" 2>&1 || rc=$?
  if [ "$rc" -eq 0 ]; then
    fail "RED $label: guard should reject the seeded $expected_hit import"
    return
  fi
  if [ "$rc" -ne 1 ]; then
    fail "RED $label: guard exited $rc, want 1 (see $out)"
    return
  fi
  local pat1="FAIL: $expected_hit"
  case "$expected_hit" in *'('*')') ;; *) pat1="$pat1 (" ;; esac
  if ! grep -qF "$pat1" "$out"; then
    fail "RED $label: guard failed without naming $pat1 (see $out)"
    return
  fi
  if [ -n "$expected_hit_2" ]; then
    local pat2="FAIL: $expected_hit_2"
    case "$expected_hit_2" in *'('*')') ;; *) pat2="$pat2 (" ;; esac
    if ! grep -qF "$pat2" "$out"; then
      fail "RED $label: guard failed without naming $pat2 (see $out)"
      return
    fi
  fi
  pass "RED $label: guard rejects and names $expected_hit"
}

seed_module() {
  local stub_module="$1" stub_pkg_dir="$2" stub_pkg_name="$3" import_path="$4" label="$5" expected="${6:-$4}"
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
  expect_guard_fail "$label" "$dir/module" "$expected"
}

# --- RED 1: core parser import via a local stub of the core module. ---
seed_core_parser_module() {
  local label="core-parser"
  local dir="$WORK/seed-$label"
  mkdir -p "$dir/module" "$dir/stub/internal/parser" "$dir/stub/apilib"
  cp -R "$MODULE/." "$dir/module/"
  printf 'module %s\n\ngo %s\n' "github.com/eshu-hq/eshu/go" "$GO_DIRECTIVE" \
    > "$dir/stub/go.mod"
  printf 'package parser\n\n// Seeded forbidden package.\nconst Seeded = true\n' \
    > "$dir/stub/internal/parser/seed.go"
  cat > "$dir/stub/apilib/apilib.go" <<'EOF'
// Package apilib is a public stub core package seeded to reach the
// internal parser package from inside the stub core module.
package apilib

import "github.com/eshu-hq/eshu/go/internal/parser"

// Seeded re-exports the forbidden parser marker.
const Seeded = parser.Seeded
EOF
  mkdir -p "$dir/module/seeddep"
  cat > "$dir/module/seeddep/seed.go" <<'EOF'
// Package seeddep exists only to seed a forbidden import.
package seeddep

import _ "github.com/eshu-hq/eshu/go/apilib"
EOF
  printf '\nrequire %s v0.0.0\n\nreplace %s => ../stub\n' \
    "github.com/eshu-hq/eshu/go" "github.com/eshu-hq/eshu/go" \
    >> "$dir/module/go.mod"
  expect_guard_fail "$label" "$dir/module" \
    "github.com/eshu-hq/eshu/go/internal/parser (core parser package)" \
    "github.com/eshu-hq/eshu/go/apilib (Eshu core module)"
}
seed_core_parser_module

# --- RED 2: tree-sitter import via a local stub. ---
seed_module "github.com/tree-sitter/go-tree-sitter" "." "treesitter" \
  "github.com/tree-sitter/go-tree-sitter" "tree-sitter" \
  "github.com/tree-sitter/go-tree-sitter (tree-sitter parser)"

# --- RED 3: named sibling eshu-sdk modules via local stubs. ---
seed_module "github.com/eshu-hq/eshu-sdk/rulepack" "." "rulepack" \
  "github.com/eshu-hq/eshu-sdk/rulepack" "sibling-rulepack" \
  "github.com/eshu-hq/eshu-sdk/rulepack (unrelated sibling eshu-sdk module)"

seed_module "github.com/eshu-hq/eshu-sdk/registry" "." "registry" \
  "github.com/eshu-hq/eshu-sdk/registry" "sibling-registry" \
  "github.com/eshu-hq/eshu-sdk/registry (unrelated sibling eshu-sdk module)"

seed_module "github.com/eshu-hq/eshu-sdk/reducer" "." "reducer" \
  "github.com/eshu-hq/eshu-sdk/reducer" "sibling-reducer" \
  "github.com/eshu-hq/eshu-sdk/reducer (unrelated sibling eshu-sdk module)"

seed_module "github.com/eshu-hq/eshu-sdk/otel" "." "otel" \
  "github.com/eshu-hq/eshu-sdk/otel" "sibling-otel" \
  "github.com/eshu-hq/eshu-sdk/otel (unrelated sibling eshu-sdk module)"

seed_module "github.com/eshu-hq/eshu-sdk/runtimecontract" "." "runtimecontract" \
  "github.com/eshu-hq/eshu-sdk/runtimecontract" "sibling-runtimecontract" \
  "github.com/eshu-hq/eshu-sdk/runtimecontract (unrelated sibling eshu-sdk module)"

# --- RED 4: unnamed future sibling (default-deny). ---
seed_module "github.com/eshu-hq/eshu-sdk/future" "." "future" \
  "github.com/eshu-hq/eshu-sdk/future" "sibling-future" \
  "github.com/eshu-hq/eshu-sdk/future (unrelated sibling eshu-sdk module)"

# --- RED 5: prefix trap. collector-extra must not match the collector allowlist. ---
seed_module "github.com/eshu-hq/eshu-sdk/collector-extra" "." "collectorextra" \
  "github.com/eshu-hq/eshu-sdk/collector-extra" "prefix-trap-collector-extra" \
  "github.com/eshu-hq/eshu-sdk/collector-extra (unrelated sibling eshu-sdk module)"

# --- RED 6: a non-allowlisted third-party dependency via a local stub. ---
seed_module "example.com/notallowed" "." "notallowed" \
  "example.com/notallowed" "not-allowlisted" \
  "example.com/notallowed (not on the dependency allowlist)"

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
printf 'collectorpack depguard: all assertions green\n'
