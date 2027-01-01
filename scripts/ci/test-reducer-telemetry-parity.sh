#!/usr/bin/env bash
# Parity guard: reducer.Telemetry is a deliberate copy of collector.Telemetry
# (the reducer module must not import the collector module). This fails when
# the bound constants or the JSON wire tags of the two copies drift, so a host
# can replay either through the same code path.
#
# Compared: every MaxTelemetry* numeric bound the reducer declares (the
# collector-only MaxTracestateLen is excluded), and the json tags of the
# Telemetry, CounterDelta, and HistogramDelta structs.
#
# Run: bash scripts/ci/test-reducer-telemetry-parity.sh

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
COLLECTOR="$ROOT/collector/telemetry.go"
REDUCER="$ROOT/reducer/telemetry.go"

for f in "$COLLECTOR" "$REDUCER"; do
  if [ ! -f "$f" ]; then
    printf 'missing %s\n' "$f" >&2
    exit 2
  fi
done

# bounds <file>: "Name=value" lines for MaxTelemetry* (excluding Tracestate).
bounds() {
  sed -nE 's/^[[:space:]]+(MaxTelemetry[A-Za-z]+)[[:space:]]+=[[:space:]]+([0-9]+).*/\1=\2/p' "$1" | sort
}

# tags <file>: "field json-tag" pairs for struct fields carrying a json tag.
tags() {
  # shellcheck disable=SC2016 # backticks are literal struct-tag delimiters
  sed -nE 's/^[[:space:]]+([A-Z][A-Za-z]*)[[:space:]]+[^`]*`json:"([^"]+)"`.*/\1 \2/p' "$1" |
    awk '$1 != "Traceparent" && $1 != "Tracestate"' | sort
}

failures=0
check() {
  local label="$1" want="$2" got="$3"
  if [ -z "$want" ]; then
    printf 'FAIL: %s: collector side is empty; parity cannot be proven\n' "$label" >&2
    failures=$((failures + 1))
  elif [ "$want" != "$got" ]; then
    printf 'FAIL: %s drifted\n--- collector\n%s\n--- reducer\n%s\n' "$label" "$want" "$got" >&2
    failures=$((failures + 1))
  else
    printf 'PASS: %s match (%s entries)\n' "$label" "$(printf '%s\n' "$want" | wc -l | tr -d ' ')"
  fi
}

check "telemetry bounds" "$(bounds "$COLLECTOR")" "$(bounds "$REDUCER")"
check "telemetry json tags" "$(tags "$COLLECTOR")" "$(tags "$REDUCER")"

if [ "$failures" -gt 0 ]; then
  exit 1
fi
printf 'reducer telemetry parity: all assertions green\n'
