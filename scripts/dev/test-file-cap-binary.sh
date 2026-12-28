#!/usr/bin/env bash
# Seeded RED/GREEN test for the gzip exemption in scripts/dev/check-file-cap.sh
# (eshu-sdk#168). Runs the real script inside throwaway git repositories:
#
#   GREEN  a .json.gz whose compressed bytes hold 600+ newlines passes
#   RED 1  a 500-line text file still fails, named
#   RED 2  a 600-line .json text file still fails (only *.gz is exempt)
#   RED 3  a 600-line file named like a gzip but with a text suffix fails
#   SEED   with the exemption removed, the same .json.gz fails, proving the
#          GREEN case exercises the exemption rather than passing by accident
#
# Run: bash scripts/dev/test-file-cap-binary.sh

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SCRIPT="$ROOT/scripts/dev/check-file-cap.sh"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT
failures=0

fail() { printf 'FAIL: %s\n' "$*" >&2; failures=$((failures + 1)); }
pass() { printf 'PASS: %s\n' "$*"; }

# new_repo <name> <script>: a git repo holding a copy of the given cap script.
new_repo() {
  local dir="$WORK/$1"
  mkdir -p "$dir/scripts/dev"
  git -C "$dir" init -q
  cp "$2" "$dir/scripts/dev/check-file-cap.sh"
  printf 'ok\n' > "$dir/small.txt"
  printf '%s' "$dir"
}

lines() { awk -v n="$1" 'BEGIN { for (i = 0; i < n; i++) print "x" }'; }

# A gzip stream with at least 600 newline (0x0a) bytes in its payload.
seed_gz() {
  awk 'BEGIN { srand(7); for (i = 0; i < 200000; i++) printf "%c", int(rand() * 256) }' \
    | gzip -n -1 > "$1"
  local nl
  nl="$(LC_ALL=C tr -cd '\n' < "$1" | wc -c | tr -d ' ')"
  if [ "$nl" -lt 500 ]; then
    fail "seed gzip has only $nl newline bytes; the GREEN case would prove nothing"
  fi
}

run_cap() { (cd "$1" && bash scripts/dev/check-file-cap.sh) >"$1.out" 2>&1; }

# --- GREEN: gzip artifact with many newline bytes passes. ---
repo="$(new_repo green "$SCRIPT")"
seed_gz "$repo/bundle.json.gz"
if run_cap "$repo"; then
  pass "GREEN .json.gz with 500+ newline bytes is exempt"
else
  fail "GREEN .json.gz should be exempt ($(cat "$repo.out"))"
fi

expect_red() {
  local label="$1" name="$2" count="$3"
  local repo
  repo="$(new_repo "red-$label" "$SCRIPT")"
  lines "$count" > "$repo/$name"
  if run_cap "$repo"; then
    fail "RED $label: $name with $count lines should fail"
  elif grep -qF "$name" "$repo.out"; then
    pass "RED $label: $name with $count lines fails and is named"
  else
    fail "RED $label: failed without naming $name ($(cat "$repo.out"))"
  fi
}
expect_red text big.txt 500
expect_red json big.json 600
expect_red suffix fake.gz.txt 600

# --- SEED: remove the exemption; the same gzip must now fail. ---
mutant="$WORK/check-file-cap-mutant.sh"
awk '/^[[:space:]]*case "\$path" in$/ { skip = 3 } skip > 0 { skip--; next } { print }' "$SCRIPT" > "$mutant"
if grep -q '\*\.gz) continue' "$mutant"; then
  fail "SEED could not remove the exemption from the script copy"
fi
repo="$(new_repo seed "$mutant")"
seed_gz "$repo/bundle.json.gz"
if run_cap "$repo"; then
  fail "SEED without the exemption the .json.gz should fail the cap"
else
  pass "SEED without the exemption the same .json.gz fails"
fi

if [ "$failures" -gt 0 ]; then
  printf '%d file-cap binary assertion(s) failed\n' "$failures" >&2
  exit 1
fi
printf 'file-cap binary exemption: all assertions green\n'
