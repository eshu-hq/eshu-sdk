#!/usr/bin/env bash
# Cross-module HTTP wire parity guard (eshu-hq/eshu-sdk#156).
#
# apicontract, wirecontract, and runtimecontract version independently with
# zero cross-module dependencies. This guard builds a scratch consumer module
# with local replace directives pointing at all three modules and proves
# byte-for-byte parity for:
#   - EnvelopeMIMEType / EnvelopeMIME across all three modules
#   - AcceptsEnvelope across wirecontract/httpwire and runtimecontract/querycontract
#   - WriteJSON (Content-Type, status, unescaped <>&, trailing newline, body bytes)
#     across wirecontract/httpwire and runtimecontract/querycontract
#   - QueryProfile, GraphBackend, ParseQueryProfile, NormalizeQueryProfile, and
#     ParseGraphBackend across wirecontract and runtimecontract/querycontract
#
# Also runs seeded RED checks against mutated scratch copies so a gutted
# parity assertion cannot pass silently.
#
# Run: bash scripts/ci/test-httpwire-parity.sh (also via `make shape`).

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
GO_DIRECTIVE="$(sed -nE 's/^go[[:space:]]+//p' "$ROOT/wirecontract/go.mod" | head -n 1)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

write_checker() {
  local dir="$1" api_dir="$2" wire_dir="$3" runtime_dir="$4"
  mkdir -p "$dir"
  cat > "$dir/go.mod" <<EOF
module httpwireparitycheck

go $GO_DIRECTIVE

require (
	github.com/eshu-hq/eshu-sdk/apicontract v0.0.0
	github.com/eshu-hq/eshu-sdk/runtimecontract v0.0.0
	github.com/eshu-hq/eshu-sdk/wirecontract v0.0.0
)

replace (
	github.com/eshu-hq/eshu-sdk/apicontract => $api_dir
	github.com/eshu-hq/eshu-sdk/runtimecontract => $runtime_dir
	github.com/eshu-hq/eshu-sdk/wirecontract => $wire_dir
)
EOF
  cat > "$dir/main.go" <<'EOF'
package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/eshu-hq/eshu-sdk/apicontract"
	"github.com/eshu-hq/eshu-sdk/runtimecontract/querycontract"
	"github.com/eshu-hq/eshu-sdk/wirecontract"
	"github.com/eshu-hq/eshu-sdk/wirecontract/httpwire"
)

func main() {
	failures := 0
	fail := func(format string, args ...any) {
		failures++
		fmt.Fprintf(os.Stderr, "FAIL: "+format+"\n", args...)
	}

	// 1. Envelope MIME constant parity across all three modules.
	if apicontract.EnvelopeMIMEType != httpwire.EnvelopeMIME {
		fail("apicontract.EnvelopeMIMEType (%q) != httpwire.EnvelopeMIME (%q)",
			apicontract.EnvelopeMIMEType, httpwire.EnvelopeMIME)
	}
	if httpwire.EnvelopeMIME != querycontract.EnvelopeMIMEType {
		fail("httpwire.EnvelopeMIME (%q) != querycontract.EnvelopeMIMEType (%q)",
			httpwire.EnvelopeMIME, querycontract.EnvelopeMIMEType)
	}

	// 2. AcceptsEnvelope parity across nil and Accept header matrix.
	acceptCases := []struct {
		name   string
		nilReq bool
		accept string
	}{
		{name: "nil request", nilReq: true},
		{name: "empty header", accept: ""},
		{name: "exact match", accept: httpwire.EnvelopeMIME},
		{name: "media list", accept: "application/json, " + httpwire.EnvelopeMIME + ";q=0.9"},
		{name: "other media type", accept: "application/json"},
		{name: "uppercase mismatch", accept: "APPLICATION/ESHU.ENVELOPE+JSON"},
	}
	for _, tc := range acceptCases {
		var req *http.Request
		if !tc.nilReq {
			var err error
			req, err = http.NewRequest(http.MethodGet, "https://eshu.example.invalid/query", nil)
			if err != nil {
				panic(err)
			}
			if tc.accept != "" {
				req.Header.Set("Accept", tc.accept)
			}
		}
		gotWire := httpwire.AcceptsEnvelope(req)
		gotQuery := querycontract.AcceptsEnvelope(req)
		if gotWire != gotQuery {
			fail("AcceptsEnvelope(%s): httpwire=%v != querycontract=%v", tc.name, gotWire, gotQuery)
		}
	}

	// 3. WriteJSON byte-for-byte parity (Content-Type, status, unescaped <>&, trailing \n).
	payloads := []struct {
		name   string
		status int
		value  any
	}{
		{
			name:   "html special chars",
			status: http.StatusOK,
			value: map[string]any{
				"expr": "a < b && c > d",
				"url":  "https://eshu.example.invalid/?a=1&b=2",
			},
		},
		{
			name:   "error status",
			status: http.StatusBadRequest,
			value:  map[string]any{"error": "Bad Request", "detail": "x < y & z > 0"},
		},
		{
			name:   "nil payload",
			status: http.StatusCreated,
			value:  nil,
		},
		{
			name:   "nested slice",
			status: http.StatusAccepted,
			value:  []string{"<tag>", "a&b", "c>d"},
		},
	}
	for _, tc := range payloads {
		wWire := httptest.NewRecorder()
		wQuery := httptest.NewRecorder()
		httpwire.WriteJSON(wWire, tc.status, tc.value)
		querycontract.WriteJSON(wQuery, tc.status, tc.value)

		if wWire.Code != tc.status || wQuery.Code != tc.status {
			fail("WriteJSON(%s): status httpwire=%d querycontract=%d want=%d",
				tc.name, wWire.Code, wQuery.Code, tc.status)
		}
		ctWire := wWire.Header().Get("Content-Type")
		ctQuery := wQuery.Header().Get("Content-Type")
		if ctWire != ctQuery || ctWire != httpwire.JSONContentType {
			fail("WriteJSON(%s): Content-Type httpwire=%q querycontract=%q want=%q",
				tc.name, ctWire, ctQuery, httpwire.JSONContentType)
		}
		bodyWire := wWire.Body.Bytes()
		bodyQuery := wQuery.Body.Bytes()
		if !bytes.Equal(bodyWire, bodyQuery) {
			fail("WriteJSON(%s): body differs:\n  httpwire:      %q\n  querycontract: %q",
				tc.name, string(bodyWire), string(bodyQuery))
		}
		if len(bodyWire) == 0 || bodyWire[len(bodyWire)-1] != '\n' {
			fail("WriteJSON(%s): missing trailing newline in %q", tc.name, string(bodyWire))
		}
		if tc.name == "html special chars" {
			if bytes.Contains(bodyWire, []byte(`\u003c`)) ||
				bytes.Contains(bodyWire, []byte(`\u003e`)) ||
				bytes.Contains(bodyWire, []byte(`\u0026`)) {
				fail("WriteJSON(%s): HTML characters were escaped in %q", tc.name, string(bodyWire))
			}
		}
	}

	// 4. QueryProfile and GraphBackend constants + parser parity across
	// wirecontract and runtimecontract/querycontract.
	profileConsts := [][2]string{
		{string(wirecontract.ProfileLocalLightweight), string(querycontract.ProfileLocalLightweight)},
		{string(wirecontract.ProfileLocalAuthoritative), string(querycontract.ProfileLocalAuthoritative)},
		{string(wirecontract.ProfileLocalFullStack), string(querycontract.ProfileLocalFullStack)},
		{string(wirecontract.ProfileProduction), string(querycontract.ProfileProduction)},
		{string(wirecontract.GraphBackendNeo4j), string(querycontract.GraphBackendNeo4j)},
		{string(wirecontract.GraphBackendNornicDB), string(querycontract.GraphBackendNornicDB)},
	}
	for i, pair := range profileConsts {
		if pair[0] != pair[1] {
			fail("profile/backend constant[%d]: wirecontract=%q != querycontract=%q", i, pair[0], pair[1])
		}
	}
	for _, raw := range []string{"", "   ", "local_lightweight", " local_authoritative ", "local_full_stack", "production", "bogus"} {
		pw, ew := wirecontract.ParseQueryProfile(raw)
		pq, eq := querycontract.ParseQueryProfile(raw)
		if string(pw) != string(pq) || (ew == nil) != (eq == nil) {
			fail("ParseQueryProfile(%q): wire=(%q,%v) != query=(%q,%v)", raw, pw, ew, pq, eq)
		}
		nw := wirecontract.NormalizeQueryProfile(raw)
		nq := querycontract.NormalizeQueryProfile(raw)
		if string(nw) != string(nq) {
			fail("NormalizeQueryProfile(%q): wire=%q != query=%q", raw, nw, nq)
		}
	}
	for _, raw := range []string{"", "   ", "neo4j", " neo4j ", "nornicdb", "bogus"} {
		bw, ew := wirecontract.ParseGraphBackend(raw)
		bq, eq := querycontract.ParseGraphBackend(raw)
		if string(bw) != string(bq) || (ew == nil) != (eq == nil) {
			fail("ParseGraphBackend(%q): wire=(%q,%v) != query=(%q,%v)", raw, bw, ew, bq, eq)
		}
		if (raw == "" || raw == "   ") && bw != wirecontract.GraphBackendNeo4j {
			fail("ParseGraphBackend(%q) = %q, want canonical default %q", raw, bw, wirecontract.GraphBackendNeo4j)
		}
	}

	if failures != 0 {
		fmt.Fprintf(os.Stderr, "httpwire-parity: %d mismatches\n", failures)
		os.Exit(1)
	}
	fmt.Println("httpwire-parity: EnvelopeMIME, AcceptsEnvelope, WriteJSON, QueryProfile, and GraphBackend match across apicontract, wirecontract, and runtimecontract/querycontract")
}
EOF
}

# --- GREEN: real modules must match byte-for-byte. ---
write_checker "$WORK/green" "$ROOT/apicontract" "$ROOT/wirecontract" "$ROOT/runtimecontract"
(cd "$WORK/green" && GOWORK=off go run .)

# --- RED 1: seeded MIME drift in apicontract must fail closed. ---
cp -R "$ROOT/apicontract" "$WORK/red-api"
sed 's|application/eshu.envelope+json|application/eshu.envelope+drifted|' \
  "$WORK/red-api/mime.go" > "$WORK/red-api/mime.go.tmp"
mv "$WORK/red-api/mime.go.tmp" "$WORK/red-api/mime.go"
write_checker "$WORK/red-mime" "$WORK/red-api" "$ROOT/wirecontract" "$ROOT/runtimecontract"
if (cd "$WORK/red-mime" && GOWORK=off go run .) >/dev/null 2>&1; then
  echo "FAIL: seeded MIME drift in apicontract was not caught" >&2
  exit 1
fi

# --- RED 2: seeded HTML-escaping drift in httpwire.WriteJSON must fail closed. ---
cp -R "$ROOT/wirecontract" "$WORK/red-wire"
sed 's|enc.SetEscapeHTML(false)|enc.SetEscapeHTML(true)|' \
  "$WORK/red-wire/httpwire/httpwire.go" > "$WORK/red-wire/httpwire/httpwire.go.tmp"
mv "$WORK/red-wire/httpwire/httpwire.go.tmp" "$WORK/red-wire/httpwire/httpwire.go"
write_checker "$WORK/red-json" "$ROOT/apicontract" "$WORK/red-wire" "$ROOT/runtimecontract"
if (cd "$WORK/red-json" && GOWORK=off go run .) >/dev/null 2>&1; then
  echo "FAIL: seeded WriteJSON HTML-escape drift in httpwire was not caught" >&2
  exit 1
fi

# --- RED 3: seeded ParseGraphBackend empty-default drift must fail closed. ---
cp -R "$ROOT/wirecontract" "$WORK/red-profile"
sed 's|case "", GraphBackendNeo4j:|case GraphBackendNeo4j:|' \
  "$WORK/red-profile/profile.go" > "$WORK/red-profile/profile.go.tmp"
mv "$WORK/red-profile/profile.go.tmp" "$WORK/red-profile/profile.go"
write_checker "$WORK/red-backend" "$ROOT/apicontract" "$WORK/red-profile" "$ROOT/runtimecontract"
if (cd "$WORK/red-backend" && GOWORK=off go run .) >/dev/null 2>&1; then
  echo "FAIL: seeded ParseGraphBackend drift in wirecontract was not caught" >&2
  exit 1
fi

echo "httpwire-parity: GREEN + seeded RED checks passed"
