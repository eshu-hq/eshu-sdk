// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package httpwire_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/eshu-hq/eshu-sdk/wirecontract/httpwire"
)

func ExampleWriteJSON() {
	recorder := httptest.NewRecorder()
	httpwire.WriteJSON(recorder, http.StatusOK, map[string]string{"q": "a<b&c"})

	fmt.Println(recorder.Code, recorder.Header().Get("Content-Type"))
	fmt.Print(recorder.Body.String())
	// Output:
	// 200 application/json; charset=utf-8
	// {"q":"a<b&c"}
}

func ExampleAcceptsEnvelope() {
	r := httptest.NewRequest(http.MethodGet, "/v1/status", nil)
	r.Header.Set("Accept", httpwire.EnvelopeMIME)

	fmt.Println(httpwire.AcceptsEnvelope(r))
	// Output: true
}

func ExampleCorrelationID() {
	r := httptest.NewRequest(http.MethodGet, "/v1/status", nil)
	r.Header.Set("X-Request-ID", " req-42 ")

	fmt.Println(httpwire.CorrelationID(r))
	// Output: req-42
}
