// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package httpwire

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// EnvelopeMIME is the media type a caller sends in Accept to negotiate the
	// canonical Eshu response envelope.
	EnvelopeMIME = "application/eshu.envelope+json"

	// JSONContentType is the Content-Type every JSON response carries.
	JSONContentType = "application/json; charset=utf-8"

	// CorrelationIDHeader and RequestIDHeader are the request headers
	// CorrelationID reads, in that order.
	CorrelationIDHeader = "X-Correlation-ID"
	RequestIDHeader     = "X-Request-ID"
)

// randRead fills p with random bytes. It is a variable so a test can drive the
// timestamp fallback in CorrelationID.
var randRead = func(p []byte) (int, error) { return rand.Read(p) }

// now returns the fallback timestamp source; a variable for tests.
var now = time.Now

// WriteJSON writes one JSON response: Content-Type JSONContentType, the given
// status, then value encoded with HTML escaping off and a trailing newline.
//
// The header and status are sent before encoding, so a value that cannot be
// encoded yields the status with an empty body rather than a second status.
// That matches core's querycontract.WriteJSON; callers that need to turn an
// encode failure into a 500 must marshal first.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", JSONContentType)
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(value)
}

// AcceptsEnvelope reports whether the request negotiated the Eshu envelope by
// naming EnvelopeMIME anywhere in its Accept header. A nil request does not.
func AcceptsEnvelope(r *http.Request) bool {
	return r != nil && strings.Contains(r.Header.Get("Accept"), EnvelopeMIME)
}

// CorrelationID returns the request's correlation identifier: the trimmed
// X-Correlation-ID header, else the trimmed X-Request-ID header, else a random
// 32-character hex identifier. If the random read fails it falls back to the
// current UTC time in nanoseconds so a response is never left without one. A
// nil request gets a generated identifier.
func CorrelationID(r *http.Request) string {
	if r != nil {
		for _, header := range []string{CorrelationIDHeader, RequestIDHeader} {
			if value := strings.TrimSpace(r.Header.Get(header)); value != "" {
				return value
			}
		}
	}
	var raw [16]byte
	if _, err := randRead(raw[:]); err != nil {
		return strconv.FormatInt(now().UTC().UnixNano(), 10)
	}
	return hex.EncodeToString(raw[:])
}
