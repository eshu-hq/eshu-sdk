#!/usr/bin/env bash
# Package raw Terraform provider schemas into terraformschema bundles.
#
# For each bundle id "<namespace>.<type>.v<major>" this reads
# <raw-dir>/<id>.json (from generate_terraform_provider_schema.sh), takes the
# resolved provider version from <raw-dir>/<id>.terraform.lock.hcl (or from
# --version), refuses a version whose major is not <major>, and runs the
# slimschema CLI, which slims the schema, proves the resource, data-source,
# sensitive and write-only counts survived, checks the document holds exactly
# the provider <namespace>/<type>, writes <out-dir>/<id>.json.gz, and upserts
# that one entry in <out-dir>/index.json.
#
# It never deletes or rewrites any other bundle: sibling majors of the same
# provider (hashicorp.aws.v5 next to hashicorp.aws.v6) and providers that share
# a prefix (hashicorp.google next to hashicorp.google-beta) are preserved.
#
# Usage:
#   scripts/package_terraform_schemas.sh [--raw-dir DIR] [--out-dir DIR]
#       [--version X.Y.Z] [<id>...]
#   (no ids: every <raw-dir>/*.json; --version needs exactly one id)

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MODULE_DIR="$ROOT/terraformschema"
RAW_DIR="$MODULE_DIR/schemas_raw"
OUT_DIR="$MODULE_DIR/schemas"
VERSION_OVERRIDE=""
ID_PATTERN='^([a-z0-9]+(-[a-z0-9]+)*)\.([a-z0-9]+(-[a-z0-9]+)*)\.v(0|[1-9][0-9]*)$'
VERSION_PATTERN='^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'

usage() {
  printf 'usage: %s [--raw-dir DIR] [--out-dir DIR] [--version X.Y.Z] [<namespace>.<type>.v<major>...]\n' "$0" >&2
  exit 2
}

ids=()
while [ $# -gt 0 ]; do
  case "$1" in
    --raw-dir) [ $# -ge 2 ] || usage; RAW_DIR="$2"; shift 2 ;;
    --out-dir) [ $# -ge 2 ] || usage; OUT_DIR="$2"; shift 2 ;;
    --version) [ $# -ge 2 ] || usage; VERSION_OVERRIDE="$2"; shift 2 ;;
    -h|--help) usage ;;
    -*) usage ;;
    *) ids+=("$1"); shift ;;
  esac
done

if [ "${#ids[@]}" -eq 0 ]; then
  for raw in "$RAW_DIR"/*.json; do
    [ -f "$raw" ] && ids+=("$(basename "$raw" .json)")
  done
fi
[ "${#ids[@]}" -gt 0 ] || { printf 'ERROR: no raw schemas in %s\n' "$RAW_DIR" >&2; exit 1; }
if [ -n "$VERSION_OVERRIDE" ] && [ "${#ids[@]}" -ne 1 ]; then
  printf 'ERROR: --version applies to exactly one bundle id\n' >&2
  exit 2
fi
[ -d "$OUT_DIR" ] || { printf 'ERROR: output dir %s does not exist\n' "$OUT_DIR" >&2; exit 1; }

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
SLIM="$WORK/slimschema"
# compress/flate output can change between Go releases, so build with the
# toolchain go.mod names. Bundles then match what CI and the refresh workflow
# produce, whatever Go is installed locally.
GO_DIRECTIVE="$(awk '$1 == "go" { print $2; exit }' "$MODULE_DIR/go.mod")"
[ -n "$GO_DIRECTIVE" ] || { printf 'ERROR: no go directive in %s/go.mod\n' "$MODULE_DIR" >&2; exit 1; }
(cd "$MODULE_DIR" && GOTOOLCHAIN="go$GO_DIRECTIVE" GOWORK=off CGO_ENABLED=0 go build -o "$SLIM" ./cmd/slimschema)

# lock_version prints the version locked for registry.terraform.io/<ns>/<type>.
lock_version() {
  local lock="$1" source="$2"
  awk -v want="provider \"registry.terraform.io/$source\"" '
    { line = tolower($0) }
    line ~ /^provider "/ { inblock = (index(line, want) == 1); next }
    inblock && line ~ /^[[:space:]]*version[[:space:]]*=/ {
      split($0, parts, "\""); print parts[2]; exit
    }
  ' "$lock"
}

package_one() {
  local id="$1"
  if [[ ! "$id" =~ $ID_PATTERN ]]; then
    printf 'ERROR: %q is not a <namespace>.<type>.v<major> bundle id\n' "$id" >&2
    return 1
  fi
  local source="${BASH_REMATCH[1]}/${BASH_REMATCH[3]}" major="${BASH_REMATCH[5]}"
  local raw="$RAW_DIR/$id.json" lock="$RAW_DIR/$id.terraform.lock.hcl" version
  [ -f "$raw" ] || { printf 'ERROR: no raw schema %s (run generate_terraform_provider_schema.sh)\n' "$raw" >&2; return 1; }

  if [ -n "$VERSION_OVERRIDE" ]; then
    version="$VERSION_OVERRIDE"
  elif [ -f "$lock" ]; then
    version="$(lock_version "$lock" "$source")"
    [ -n "$version" ] || { printf 'ERROR: %s does not lock %s\n' "$lock" "$source" >&2; return 1; }
  else
    printf 'ERROR: no lock file %s and no --version\n' "$lock" >&2
    return 1
  fi
  if [[ ! "$version" =~ $VERSION_PATTERN ]]; then
    printf 'ERROR: %s version %q is not an exact X.Y.Z release\n' "$id" "$version" >&2
    return 1
  fi
  if [ "${version%%.*}" != "$major" ]; then
    printf 'ERROR: %s resolved version %s is not major v%s\n' "$id" "$version" "$major" >&2
    return 1
  fi
  "$SLIM" -in "$raw" -source "$source" -major "$major" -version "$version" -out-dir "$OUT_DIR"
}

for id in "${ids[@]}"; do
  package_one "$id"
done
printf 'Bundles and index.json updated in %s\n' "$OUT_DIR"
