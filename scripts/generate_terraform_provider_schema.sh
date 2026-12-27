#!/usr/bin/env bash
# Generate raw Terraform provider schemas for terraformschema bundles.
#
# For each bundle id "<namespace>.<type>.v<major>" this copies
# terraformschema/terraform_providers/<id>/versions.tf into a private temp
# directory, runs `terraform init` and `terraform providers schema -json`
# there, and writes:
#
#   <raw-dir>/<id>.json                  raw schema (gitignored)
#   <raw-dir>/<id>.terraform.lock.hcl    resolved lock file (gitignored)
#
# The provider directories are never written to, so no .terraform/ or lock
# file lands in the tree. Set TF_PLUGIN_CACHE_DIR to reuse downloads.
#
# Usage:
#   scripts/generate_terraform_provider_schema.sh [--raw-dir DIR] [<id>...]
#   (no ids: every directory under terraformschema/terraform_providers/)
#
# Next: scripts/package_terraform_schemas.sh [<id>...]

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROVIDERS_DIR="$ROOT/terraformschema/terraform_providers"
RAW_DIR="$ROOT/terraformschema/schemas_raw"
ID_PATTERN='^[a-z0-9]+(-[a-z0-9]+)*\.[a-z0-9]+(-[a-z0-9]+)*\.v(0|[1-9][0-9]*)$'

usage() {
  printf 'usage: %s [--raw-dir DIR] [<namespace>.<type>.v<major>...]\n' "$0" >&2
  exit 2
}

ids=()
while [ $# -gt 0 ]; do
  case "$1" in
    --raw-dir) [ $# -ge 2 ] || usage; RAW_DIR="$2"; shift 2 ;;
    -h|--help) usage ;;
    -*) usage ;;
    *) ids+=("$1"); shift ;;
  esac
done

command -v terraform >/dev/null || { printf 'ERROR: terraform CLI not found\n' >&2; exit 1; }
command -v jq >/dev/null || { printf 'ERROR: jq not found\n' >&2; exit 1; }

if [ "${#ids[@]}" -eq 0 ]; then
  for dir in "$PROVIDERS_DIR"/*/; do
    [ -d "$dir" ] && ids+=("$(basename "$dir")")
  done
fi
[ "${#ids[@]}" -gt 0 ] || { printf 'ERROR: no provider directories in %s\n' "$PROVIDERS_DIR" >&2; exit 1; }

mkdir -p "$RAW_DIR"
WORK_ROOT="$(mktemp -d)"
trap 'rm -rf "$WORK_ROOT"' EXIT

generate() {
  local id="$1"
  if [[ ! "$id" =~ $ID_PATTERN ]]; then
    printf 'ERROR: %q is not a <namespace>.<type>.v<major> bundle id\n' "$id" >&2
    return 1
  fi
  local src="$PROVIDERS_DIR/$id/versions.tf"
  [ -f "$src" ] || { printf 'ERROR: missing %s\n' "$src" >&2; return 1; }

  local work="$WORK_ROOT/$id"
  mkdir -p "$work"
  cp "$src" "$work/versions.tf"

  printf '==> %s: terraform init\n' "$id"
  if ! (cd "$work" && TF_DATA_DIR="$work/.terraform" terraform init -input=false -no-color -backend=false >"$work/init.log" 2>&1); then
    cat "$work/init.log" >&2
    printf 'ERROR: terraform init failed for %s\n' "$id" >&2
    return 1
  fi
  printf '==> %s: terraform providers schema -json\n' "$id"
  (cd "$work" && TF_DATA_DIR="$work/.terraform" terraform providers schema -json) >"$work/schema.json"
  jq -e '.provider_schemas | length == 1' "$work/schema.json" >/dev/null || {
    printf 'ERROR: %s schema does not hold exactly one provider\n' "$id" >&2
    return 1
  }
  mv "$work/schema.json" "$RAW_DIR/$id.json"
  cp "$work/.terraform.lock.hcl" "$RAW_DIR/$id.terraform.lock.hcl"
  printf '    %s resources, %s data sources -> %s\n' \
    "$(jq '[.provider_schemas[].resource_schemas // {} | length] | add' "$RAW_DIR/$id.json")" \
    "$(jq '[.provider_schemas[].data_source_schemas // {} | length] | add' "$RAW_DIR/$id.json")" \
    "$RAW_DIR/$id.json"
  rm -rf "$work"
}

for id in "${ids[@]}"; do
  generate "$id"
done
printf 'Raw schemas in %s. Next: scripts/package_terraform_schemas.sh\n' "$RAW_DIR"
