#!/usr/bin/env bash
# Guard test for scripts/package_terraform_schemas.sh (eshu-sdk#168). Uses
# synthetic raw schemas and lock files in a temp dir (no terraform, no
# network, never the real terraformschema/schemas/):
#
#   KEEP 1  packaging hashicorp.aws.v6 preserves hashicorp.aws.v5
#   KEEP 2  packaging hashicorp.google.v6 preserves hashicorp.google-beta.v8
#   ORDER   index.json sorts fastly v9 before v10 (numeric, not lexical)
#   RED 1   a lock-file version of another major fails closed, nothing written
#   RED 2   a raw schema holding a different provider fails closed
#   RED 3   a missing lock file without --version fails closed
#   RED 4   a malformed bundle id fails closed
#   RED 5   a lock file that does not lock the provider fails closed
#   OVERRIDE --version packages without a lock file
#   USAGE   --version with several ids exits 2
#
# Run: bash scripts/ci/test-package-terraform-schemas.sh

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
PACKAGE="$ROOT/scripts/package_terraform_schemas.sh"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
RAW="$WORK/raw"
OUT="$WORK/schemas"
mkdir -p "$RAW" "$OUT"
failures=0

fail() { printf 'FAIL: %s\n' "$*" >&2; failures=$((failures + 1)); }
pass() { printf 'PASS: %s\n' "$*"; }

# raw <id> <provider-key> <resource-type>
raw() {
  printf '{"format_version":"1.0","provider_schemas":{"%s":{"resource_schemas":{"%s":{"block":{"attributes":{"name":{"type":"string","required":true},"pw":{"type":"string","sensitive":true}}}}},"data_source_schemas":{}}}}\n' \
    "$2" "$3" > "$RAW/$1.json"
}

# lock <id> <source> <version>
lock() {
  cat > "$RAW/$1.terraform.lock.hcl" <<EOF
# This file is maintained automatically by "terraform init".
# Manual edits may be lost in future updates.

provider "registry.terraform.io/$2" {
  version     = "$3"
  constraints = "~> ${3%%.*}.0"
  hashes = [
    "h1:AAAA=",
  ]
}
EOF
}

pkg() { bash "$PACKAGE" --raw-dir "$RAW" --out-dir "$OUT" "$@" >"$WORK/last.out" 2>&1; }

index_files() {
  sed -nE 's/.*"file":"([^"]+)".*/\1/p' "$OUT/index.json" | tr '\n' ' '
}

snapshot() { (cd "$OUT" && cksum ./* 2>/dev/null | LC_ALL=C sort) > "$WORK/$1.sum"; }

# --- KEEP 1: aws v5 then v6. ---
raw hashicorp.aws.v5 registry.terraform.io/hashicorp/aws aws_old
lock hashicorp.aws.v5 hashicorp/aws 5.100.0
raw hashicorp.aws.v6 registry.terraform.io/hashicorp/aws aws_new
lock hashicorp.aws.v6 hashicorp/aws 6.75.0
if pkg hashicorp.aws.v5 && pkg hashicorp.aws.v6 &&
  [ -f "$OUT/hashicorp.aws.v5.json.gz" ] && [ -f "$OUT/hashicorp.aws.v6.json.gz" ] &&
  [ "$(index_files)" = "hashicorp.aws.v5.json.gz hashicorp.aws.v6.json.gz " ]; then
  pass "KEEP 1 packaging hashicorp.aws.v6 preserves hashicorp.aws.v5"
else
  fail "KEEP 1 sibling major lost: $(index_files) ($(cat "$WORK/last.out"))"
fi

# --- KEEP 2: google-beta then google. ---
raw hashicorp.google-beta.v8 registry.terraform.io/hashicorp/google-beta google_x
lock hashicorp.google-beta.v8 hashicorp/google-beta 8.12.0
raw hashicorp.google.v6 registry.terraform.io/hashicorp/google google_x
# The lock lists google-beta first: the parser must not take its version.
lock hashicorp.google.v6 hashicorp/google 6.50.0
{ printf 'provider "registry.terraform.io/hashicorp/google-beta" {\n  version = "8.1.0"\n}\n'; cat "$RAW/hashicorp.google.v6.terraform.lock.hcl"; } > "$WORK/l"
mv "$WORK/l" "$RAW/hashicorp.google.v6.terraform.lock.hcl"
if pkg hashicorp.google-beta.v8 && pkg hashicorp.google.v6 &&
  [ -f "$OUT/hashicorp.google-beta.v8.json.gz" ] && [ -f "$OUT/hashicorp.google.v6.json.gz" ] &&
  grep -q '"file":"hashicorp.google.v6.json.gz","source":"hashicorp/google","major":6,"version":"6.50.0"' "$OUT/index.json"; then
  pass "KEEP 2 packaging hashicorp.google.v6 preserves hashicorp.google-beta.v8"
else
  fail "KEEP 2 prefix sibling lost or wrong version: $(index_files) ($(cat "$WORK/last.out"))"
fi

# --- ORDER: numeric major sort. ---
raw fastly.fastly.v10 registry.terraform.io/fastly/fastly fastly_new
lock fastly.fastly.v10 fastly/fastly 10.6.0
raw fastly.fastly.v9 registry.terraform.io/fastly/fastly fastly_old
lock fastly.fastly.v9 fastly/fastly 9.1.0
if pkg fastly.fastly.v10 && pkg fastly.fastly.v9 &&
  [ "$(index_files)" = "fastly.fastly.v9.json.gz fastly.fastly.v10.json.gz hashicorp.aws.v5.json.gz hashicorp.aws.v6.json.gz hashicorp.google.v6.json.gz hashicorp.google-beta.v8.json.gz " ]; then
  pass "ORDER index.json sorts by (source, numeric major)"
else
  fail "ORDER unexpected index order: $(index_files)"
fi

expect_red() {
  local label="$1" want="$2"
  shift 2
  snapshot before
  local rc=0
  pkg "$@" || rc=$?
  snapshot after
  if [ "$rc" -eq 0 ]; then
    fail "RED $label: packaging should fail"
  elif ! cmp -s "$WORK/before.sum" "$WORK/after.sum"; then
    fail "RED $label: a failed run changed the bundle directory"
  elif ! grep -qF "$want" "$WORK/last.out"; then
    fail "RED $label: failed without saying '$want' ($(cat "$WORK/last.out"))"
  else
    pass "RED $label: fails closed ($want)"
  fi
}

raw hashicorp.kubernetes.v3 registry.terraform.io/hashicorp/kubernetes k8s_x
lock hashicorp.kubernetes.v3 hashicorp/kubernetes 2.38.0
expect_red "major mismatch" "is not major v3" hashicorp.kubernetes.v3

raw hashicorp.helm.v3 registry.terraform.io/hashicorp/kubernetes k8s_x
lock hashicorp.helm.v3 hashicorp/helm 3.3.0
expect_red "provider mismatch" "not hashicorp/helm" hashicorp.helm.v3

raw hashicorp.vault.v5 registry.terraform.io/hashicorp/vault vault_x
expect_red "missing lock" "no lock file" hashicorp.vault.v5

raw bad 'registry.terraform.io/hashicorp/aws' aws_x
expect_red "bad id" "bundle id" bad

lock hashicorp.vault.v5 hashicorp/other 5.14.0
expect_red "unlocked provider" "does not lock hashicorp/vault" hashicorp.vault.v5

# --- OVERRIDE: --version replaces the lock file. ---
rm -f "$RAW/hashicorp.vault.v5.terraform.lock.hcl"
if pkg --version 5.14.0 hashicorp.vault.v5 && grep -q '"source":"hashicorp/vault","major":5,"version":"5.14.0"' "$OUT/index.json"; then
  pass "OVERRIDE --version packages without a lock file"
else
  fail "OVERRIDE --version failed: $(cat "$WORK/last.out")"
fi
expect_red "override major" "is not major v5" --version 4.0.0 hashicorp.vault.v5

# --- USAGE: --version with several ids. ---
rc=0
pkg --version 5.0.0 hashicorp.aws.v5 hashicorp.aws.v6 || rc=$?
if [ "$rc" -eq 2 ]; then
  pass "USAGE --version with several ids exits 2"
else
  fail "USAGE --version with several ids exited $rc, want 2"
fi

if [ "$failures" -gt 0 ]; then
  printf '%d packaging assertion(s) failed\n' "$failures" >&2
  exit 1
fi
printf 'package-terraform-schemas: all assertions green\n'
