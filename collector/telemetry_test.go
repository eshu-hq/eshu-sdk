// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package collector

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestTraceContextValidationAndRoundTrip(t *testing.T) {
	t.Parallel()

	claim := readFixture(t, "complete").Claim
	validTP := "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"

	for _, proto := range []string{ProtocolVersionV1Alpha3, ProtocolVersionV1Alpha4} {
		req := Request{
			ProtocolVersion: proto,
			Claim:           claim,
			Contract:        Contract{ProtocolVersion: proto},
			TraceContext: &TraceContext{
				Traceparent: validTP,
				Tracestate:  "eshu=active,vendor=1",
			},
		}
		if err := req.Validate(); err != nil {
			t.Fatalf("Validate(%s) with TraceContext error = %v", proto, err)
		}
		raw, err := json.Marshal(req)
		if err != nil {
			t.Fatalf("Marshal(%s): %v", proto, err)
		}
		var decoded Request
		dec := json.NewDecoder(bytes.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&decoded); err != nil {
			t.Fatalf("strict Decode(%s): %v", proto, err)
		}
		if decoded.TraceContext == nil || decoded.TraceContext.Traceparent != validTP || decoded.TraceContext.Tracestate != "eshu=active,vendor=1" {
			t.Fatalf("round-trip TraceContext = %+v", decoded.TraceContext)
		}
	}

	// Legacy v1alpha1/v1alpha2 protocols reject wire trace_context so strict old decoders never break.
	for _, legacyProto := range []string{ProtocolVersionV1Alpha1, ProtocolVersionV1Alpha2} {
		req := Request{
			ProtocolVersion: legacyProto,
			Claim:           claim,
			Contract:        Contract{ProtocolVersion: legacyProto},
			TraceContext:    &TraceContext{Traceparent: validTP},
		}
		err := req.Validate()
		if !errors.Is(err, ErrInvalidRequest) {
			t.Fatalf("Validate(%s) with TraceContext = %v, want ErrInvalidRequest", legacyProto, err)
		}
		var ve *ValidationError
		if !errors.As(err, &ve) || ve.Field != "trace_context" {
			t.Fatalf("Validate(%s) ValidationError = %+v, want field trace_context", legacyProto, ve)
		}
	}

	// Nil TraceContext omits trace_context completely for backwards compatibility.
	reqNoTrace := Request{
		ProtocolVersion: ProtocolVersionV1Alpha1,
		Claim:           claim,
		Contract:        Contract{ProtocolVersion: ProtocolVersionV1Alpha1},
	}
	raw, err := json.Marshal(reqNoTrace)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "trace_context") {
		t.Fatalf("nil TraceContext marshaled trace_context: %s", raw)
	}
	if err := (&TraceContext{}).Validate(); err != nil {
		t.Fatalf("empty TraceContext should be valid: %v", err)
	}

	// Negative validation cases.
	badCases := map[string]*TraceContext{
		"tracestate without traceparent": {Tracestate: "eshu=1"},
		"malformed traceparent":          {Traceparent: "not-valid"},
		"uppercase traceparent":          {Traceparent: "00-4BF92F3577B34DA6A3CE929D0E0E4736-00F067AA0BA902B7-01"},
		"version ff":                     {Traceparent: "ff-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"},
		"zero trace id":                  {Traceparent: "00-00000000000000000000000000000000-00f067aa0ba902b7-01"},
		"zero span id":                   {Traceparent: "00-4bf92f3577b34da6a3ce929d0e0e4736-0000000000000000-01"},
		"oversized tracestate":           {Traceparent: validTP, Tracestate: strings.Repeat("a", MaxTracestateLen+1)},
		"control char in tracestate":     {Traceparent: validTP, Tracestate: "eshu=1\nforged"},
	}
	for name, tc := range badCases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			req := Request{
				ProtocolVersion: ProtocolVersionV1Alpha3,
				Claim:           claim,
				Contract:        Contract{ProtocolVersion: ProtocolVersionV1Alpha3},
				TraceContext:    tc,
			}
			err := req.Validate()
			if !errors.Is(err, ErrInvalidRequest) {
				t.Fatalf("Validate() error = %v, want ErrInvalidRequest", err)
			}
			var ve *ValidationError
			if !errors.As(err, &ve) || !strings.HasPrefix(ve.Field, "trace_context.") {
				t.Fatalf("ValidationError = %+v, want field under trace_context.", ve)
			}
		})
	}
}

func TestResultTelemetryRoundTripAndBackwardsCompat(t *testing.T) {
	t.Parallel()

	base := readFixture(t, "complete")
	// Nil Telemetry omits telemetry key for backwards compatibility.
	rawNoTelemetry, err := json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawNoTelemetry), `"telemetry"`) {
		t.Fatalf("nil Telemetry marshaled telemetry key: %s", rawNoTelemetry)
	}

	base.Telemetry = &Telemetry{
		Counters: []CounterDelta{
			{
				Name:   "eshu_collector_api_requests_total",
				Unit:   "{request}",
				Labels: map[string]string{"outcome": "ok", "collector": "github"},
				Value:  42,
			},
		},
		Histograms: []HistogramDelta{
			{
				Name:         "eshu_collector_request_duration_seconds",
				Unit:         "s",
				Labels:       map[string]string{"collector": "github"},
				Bounds:       []float64{0.1, 0.5, 1.0},
				BucketCounts: []uint64{1, 2, 0, 1},
				Count:        4,
				Sum:          2.35,
			},
		},
	}

	validator := NewValidator(testContract())
	if _, err := validator.ValidateResult(base); err != nil {
		t.Fatalf("ValidateResult with valid Telemetry failed: %v", err)
	}

	raw, err := json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Result
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&decoded); err != nil {
		t.Fatalf("strict Decode Result with Telemetry: %v", err)
	}
	if decoded.Telemetry == nil || len(decoded.Telemetry.Counters) != 1 || len(decoded.Telemetry.Histograms) != 1 {
		t.Fatalf("decoded Telemetry = %+v", decoded.Telemetry)
	}
	if _, err := validator.ValidateResult(decoded); err != nil {
		t.Fatalf("ValidateResult(decoded) error = %v", err)
	}
}

func TestTelemetryValidationRejectsMalformedAndUnbounded(t *testing.T) {
	t.Parallel()

	tooManyLabels := make(map[string]string, MaxTelemetryLabels+1)
	for i := 0; i <= MaxTelemetryLabels; i++ {
		tooManyLabels[fmt.Sprintf("label_%d", i)] = "v"
	}

	tooManySeries := make([]CounterDelta, MaxTelemetrySeries+1)
	for i := range tooManySeries {
		tooManySeries[i] = CounterDelta{Name: fmt.Sprintf("eshu_metric_%d", i), Value: 1}
	}

	tooManyBounds := make([]float64, MaxTelemetryHistogramBuckets+1)
	tooManyCounts := make([]uint64, MaxTelemetryHistogramBuckets+2)
	for i := range tooManyBounds {
		tooManyBounds[i] = float64(i + 1)
	}

	cases := []struct {
		name      string
		telemetry *Telemetry
		wantField string
	}{
		{
			name:      "oversized series count",
			telemetry: &Telemetry{Counters: tooManySeries},
			wantField: "telemetry",
		},
		{
			name:      "empty metric name",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "", Value: 1}}},
			wantField: "telemetry.counters[0].name",
		},
		{
			name:      "uppercase metric name",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "Eshu_Metric", Value: 1}}},
			wantField: "telemetry.counters[0].name",
		},
		{
			name:      "consecutive dots in metric name",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "eshu..metric", Value: 1}}},
			wantField: "telemetry.counters[0].name",
		},
		{
			name:      "oversized metric name",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "a" + strings.Repeat("b", MaxTelemetryMetricNameLen), Value: 1}}},
			wantField: "telemetry.counters[0].name",
		},
		{
			name:      "whitespace unit",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "eshu_count", Unit: "per sec", Value: 1}}},
			wantField: "telemetry.counters[0].unit",
		},
		{
			name:      "oversized unit",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "eshu_count", Unit: strings.Repeat("s", MaxTelemetryUnitLen+1), Value: 1}}},
			wantField: "telemetry.counters[0].unit",
		},
		{
			name:      "oversized label map",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "eshu_count", Labels: tooManyLabels, Value: 1}}},
			wantField: "telemetry.counters[0].labels",
		},
		{
			name:      "malformed label key",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "eshu_count", Labels: map[string]string{"Bad-Key": "x"}, Value: 1}}},
			wantField: "telemetry.counters[0].labels",
		},
		{
			name:      "sensitive label key",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "eshu_count", Labels: map[string]string{"api_token": "x"}, Value: 1}}},
			wantField: "telemetry.counters[0].labels.api_token",
		},
		{
			name:      "oversized label value",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "eshu_count", Labels: map[string]string{"outcome": strings.Repeat("x", MaxTelemetryLabelValueLen+1)}, Value: 1}}},
			wantField: "telemetry.counters[0].labels.outcome",
		},
		{
			name:      "control char in label value",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "eshu_count", Labels: map[string]string{"outcome": "ok\nbad"}, Value: 1}}},
			wantField: "telemetry.counters[0].labels.outcome",
		},
		{
			name:      "negative counter delta",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "eshu_count", Value: -1}}},
			wantField: "telemetry.counters[0].value",
		},
		{
			name:      "NaN counter delta",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "eshu_count", Value: math.NaN()}}},
			wantField: "telemetry.counters[0].value",
		},
		{
			name:      "Inf counter delta",
			telemetry: &Telemetry{Counters: []CounterDelta{{Name: "eshu_count", Value: math.Inf(1)}}},
			wantField: "telemetry.counters[0].value",
		},
		{
			name: "duplicate counter series",
			telemetry: &Telemetry{Counters: []CounterDelta{
				{Name: "eshu_count", Labels: map[string]string{"a": "1"}, Value: 1},
				{Name: "eshu_count", Labels: map[string]string{"a": "1"}, Value: 2},
			}},
			wantField: "telemetry.counters[1]",
		},
		{
			name: "histogram too many bounds",
			telemetry: &Telemetry{Histograms: []HistogramDelta{{
				Name: "eshu_dur", Bounds: tooManyBounds, BucketCounts: tooManyCounts, Count: 0, Sum: 0,
			}}},
			wantField: "telemetry.histograms[0].bounds",
		},
		{
			name: "histogram non-increasing bounds",
			telemetry: &Telemetry{Histograms: []HistogramDelta{{
				Name: "eshu_dur", Bounds: []float64{1.0, 1.0}, BucketCounts: []uint64{0, 0, 0}, Count: 0, Sum: 0,
			}}},
			wantField: "telemetry.histograms[0].bounds[1]",
		},
		{
			name: "histogram NaN bound",
			telemetry: &Telemetry{Histograms: []HistogramDelta{{
				Name: "eshu_dur", Bounds: []float64{math.NaN()}, BucketCounts: []uint64{0, 0}, Count: 0, Sum: 0,
			}}},
			wantField: "telemetry.histograms[0].bounds[0]",
		},
		{
			name: "histogram bucket count length mismatch",
			telemetry: &Telemetry{Histograms: []HistogramDelta{{
				Name: "eshu_dur", Bounds: []float64{0.5, 1.0}, BucketCounts: []uint64{1, 1}, Count: 2, Sum: 1.0,
			}}},
			wantField: "telemetry.histograms[0].bucket_counts",
		},
		{
			name: "sensitive label value bearer",
			telemetry: &Telemetry{Counters: []CounterDelta{{
				Name: "eshu_reqs", Labels: map[string]string{"status": "Bearer eyJhbGciOiJIUzI1NiJ9"}, Value: 1,
			}}},
			wantField: "telemetry.counters[0].labels.status",
		},
		{
			name: "sensitive label value aws key",
			telemetry: &Telemetry{Counters: []CounterDelta{{
				Name: "eshu_reqs", Labels: map[string]string{"caller": "AKIAIOSFODNN7EXAMPLE"}, Value: 1,
			}}},
			wantField: "telemetry.counters[0].labels.caller",
		},
		{
			name: "sensitive label value url credentials",
			telemetry: &Telemetry{Counters: []CounterDelta{{
				Name: "eshu_reqs", Labels: map[string]string{"remote": "https://user:s3cr3t@example.com/repo"}, Value: 1,
			}}},
			wantField: "telemetry.counters[0].labels.remote",
		},
		{
			name: "histogram nil bounds",
			telemetry: &Telemetry{Histograms: []HistogramDelta{{
				Name: "eshu_dur", Bounds: nil, BucketCounts: []uint64{1}, Count: 1, Sum: 0.5,
			}}},
			wantField: "telemetry.histograms[0].bounds",
		},
		{
			name: "histogram NaN sum",
			telemetry: &Telemetry{Histograms: []HistogramDelta{{
				Name: "eshu_dur", Bounds: []float64{0.5}, BucketCounts: []uint64{1, 0}, Count: 1, Sum: math.NaN(),
			}}},
			wantField: "telemetry.histograms[0].sum",
		},
		{
			name: "histogram count mismatch",
			telemetry: &Telemetry{Histograms: []HistogramDelta{{
				Name: "eshu_dur", Bounds: []float64{0.5}, BucketCounts: []uint64{1, 2}, Count: 2, Sum: 1.5,
			}}},
			wantField: "telemetry.histograms[0].count",
		},
		{
			name: "histogram bucket sum overflow",
			telemetry: &Telemetry{Histograms: []HistogramDelta{{
				Name: "eshu_dur", Bounds: []float64{0.5}, BucketCounts: []uint64{math.MaxUint64, 1}, Count: 0, Sum: 1.0,
			}}},
			wantField: "telemetry.histograms[0].bucket_counts",
		},
		{
			name: "duplicate histogram series",
			telemetry: &Telemetry{Histograms: []HistogramDelta{
				{Name: "eshu_dur", Bounds: []float64{1}, BucketCounts: []uint64{1, 0}, Count: 1, Sum: 0.5},
				{Name: "eshu_dur", Bounds: []float64{1}, BucketCounts: []uint64{0, 1}, Count: 1, Sum: 2.0},
			}},
			wantField: "telemetry.histograms[1]",
		},
	}

	validator := NewValidator(testContract())
	base := readFixture(t, "complete")

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			candidate := cloneResult(base)
			candidate.Telemetry = tc.telemetry
			_, err := validator.ValidateResult(candidate)
			if !errors.Is(err, ErrInvalidTelemetry) {
				t.Fatalf("ValidateResult() error = %v, want ErrInvalidTelemetry", err)
			}
			var ve *ValidationError
			if !errors.As(err, &ve) || ve.Field != tc.wantField {
				t.Fatalf("ValidationError = %+v, want field %q", ve, tc.wantField)
			}
		})
	}
}
