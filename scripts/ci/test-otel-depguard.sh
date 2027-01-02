#!/usr/bin/env bash
# Seeded RED/GREEN test for the otel dependency guard (eshu-sdk#182, ADR-0006).
# Exercises the real scripts/ci/check-otel-deps.sh:
#
#   GREEN  the real module passes, production and test closures
#   RED 1  a seeded import reaching a stub core parser package fails, named
#   RED 2  a seeded import of a stub tree-sitter package fails, named
#   RED 3  a seeded import of a stub hashicorp/hcl/v2 package fails, named
#   RED 4  a seeded import of an unrelated sibling eshu-sdk module fails, named
#   RED 5  a seeded import of jackc/pgx/v5 fails, named
#   USAGE  a missing module dir exits 2
#
# Stubs are local replace targets, so the seeds need no network.
#
# Run: bash scripts/ci/test-otel-depguard.sh

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SCRIPT="$ROOT/scripts/ci/check-otel-deps.sh"
MODULE="$ROOT/otel"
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

prepare_seed_dir() {
  local dir="$1"
  mkdir -p "$dir/module"
  cp -R "$MODULE/." "$dir/module/"
  ln -s "$ROOT/collector" "$dir/collector"
  ln -s "$ROOT/runtimecontract" "$dir/runtimecontract"
}

seed_module() {
  local stub_module="$1" stub_pkg_dir="$2" stub_pkg_name="$3" import_path="$4" label="$5" expected="${6:-$4}" stub_ver="${7:-v0.0.0}"
  local dir="$WORK/seed-$label"
  prepare_seed_dir "$dir"
  mkdir -p "$dir/stub/$stub_pkg_dir"
  printf 'module %s\n\ngo %s\n' "$stub_module" "$GO_DIRECTIVE" > "$dir/stub/go.mod"
  printf 'package %s\n\n// Seeded forbidden package.\nconst Seeded = true\n' \
    "$stub_pkg_name" > "$dir/stub/$stub_pkg_dir/seed.go"
  mkdir -p "$dir/module/seeddep"
  cat > "$dir/module/seeddep/seed.go" <<EOF
// Package seeddep exists only to seed a forbidden import.
package seeddep

import _ "$import_path"
EOF
  printf '\nrequire %s %s\n\nreplace %s => ../stub\n' "$stub_module" "$stub_ver" "$stub_module" \
    >> "$dir/module/go.mod"
  expect_guard_fail "$label" "$dir/module" "$expected"
}

# --- RED 1: core parser import via a local stub of the core module. ---
seed_core_parser_module() {
  local label="core-parser"
  local dir="$WORK/seed-$label"
  prepare_seed_dir "$dir"
  mkdir -p "$dir/stub/internal/parser" "$dir/stub/apilib"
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

# --- RED 3: hashicorp/hcl/v2 import via a local stub. ---
seed_module "github.com/hashicorp/hcl/v2" "." "hcl" \
  "github.com/hashicorp/hcl/v2" "hcl-v2" \
  "github.com/hashicorp/hcl/v2 (HCL parser)" "v2.0.0"

# --- RED 4: unrelated sibling eshu-sdk modules via local stubs (including rulepack, registry, and default-deny future siblings). ---
seed_module "github.com/eshu-hq/eshu-sdk/workflowv1" "." "workflowv1" \
  "github.com/eshu-hq/eshu-sdk/workflowv1" "sibling-sdk" \
  "github.com/eshu-hq/eshu-sdk/workflowv1 (unrelated sibling eshu-sdk module)"

# --- RED 4b: sibling reducer eshu-sdk module via a local stub (explicit coverage; default-deny also covers it). ---
seed_module "github.com/eshu-hq/eshu-sdk/reducer" "." "reducer" \
  "github.com/eshu-hq/eshu-sdk/reducer" "sibling-sdk-reducer" \
  "github.com/eshu-hq/eshu-sdk/reducer (unrelated sibling eshu-sdk module)"

seed_module "github.com/eshu-hq/eshu-sdk/rulepack" "." "rulepack" \
  "github.com/eshu-hq/eshu-sdk/rulepack" "sibling-rulepack" \
  "github.com/eshu-hq/eshu-sdk/rulepack (unrelated sibling eshu-sdk module)"

seed_module "github.com/eshu-hq/eshu-sdk/registry" "." "registry" \
  "github.com/eshu-hq/eshu-sdk/registry" "sibling-registry" \
  "github.com/eshu-hq/eshu-sdk/registry (unrelated sibling eshu-sdk module)"

seed_module "github.com/eshu-hq/eshu-sdk/futuremod" "." "futuremod" \
  "github.com/eshu-hq/eshu-sdk/futuremod" "sibling-future" \
  "github.com/eshu-hq/eshu-sdk/futuremod (unrelated sibling eshu-sdk module)"

seed_module "github.com/eshu-hq/eshu-sdk/collectorpack" "." "collectorpack" \
  "github.com/eshu-hq/eshu-sdk/collectorpack" "sibling-collectorpack" \
  "github.com/eshu-hq/eshu-sdk/collectorpack (unrelated sibling eshu-sdk module)"

# --- RED 5: jackc/pgx/v5 storage client library via a local stub. ---
seed_module "github.com/jackc/pgx/v5" "." "pgx" \
  "github.com/jackc/pgx/v5" "pgx" \
  "github.com/jackc/pgx/v5 (storage/graph driver library)" "v5.0.0"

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
printf 'otel depguard: all assertions green\n'
