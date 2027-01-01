// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package reducer

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func validTelemetry() *Telemetry {
	return &Telemetry{
		Counters: []CounterDelta{{Name: "reducer.intents.emitted", Unit: "{intent}", Labels: map[string]string{"domain": "workload"}, Value: 3}},
		Histograms: []HistogramDelta{{
			Name: "reducer.claim.duration", Unit: "s", Bounds: []float64{0.1, 1}, BucketCounts: []uint64{1, 2, 0}, Count: 3, Sum: 0.7,
		}},
	}
}

func TestTelemetryValidate(t *testing.T) {
	t.Parallel()
	var nilTelemetry *Telemetry
	if err := nilTelemetry.Validate(); err != nil {
		t.Fatalf("nil telemetry: %v", err)
	}
	if err := validTelemetry().Validate(); err != nil {
		t.Fatalf("valid telemetry: %v", err)
	}
	tests := []struct {
		name   string
		mutate func(*Telemetry)
	}{
		{"name", func(x *Telemetry) { x.Counters[0].Name = "Bad Name" }},
		{"name double dot", func(x *Telemetry) { x.Counters[0].Name = "a..b" }},
		{"unit", func(x *Telemetry) { x.Counters[0].Unit = "has space" }},
		{"negative", func(x *Telemetry) { x.Counters[0].Value = -1 }},
		{"nan", func(x *Telemetry) { x.Counters[0].Value = math.NaN() }},
		{"duplicate counter", func(x *Telemetry) { x.Counters = append(x.Counters, x.Counters[0]) }},
		{"label key", func(x *Telemetry) { x.Counters[0].Labels = map[string]string{"Bad Key": "v"} }},
		{"secret label key", func(x *Telemetry) { x.Counters[0].Labels = map[string]string{"api_key": "v"} }},
		{"secret label value", func(x *Telemetry) { x.Counters[0].Labels = map[string]string{"k": "Bearer abcdefghijklmnop"} }},
		{"label value control", func(x *Telemetry) { x.Counters[0].Labels = map[string]string{"k": "a\nb"} }},
		{"too many labels", func(x *Telemetry) {
			x.Counters[0].Labels = map[string]string{}
			for i := 0; i <= MaxTelemetryLabels; i++ {
				x.Counters[0].Labels[strings.Repeat("a", i+1)] = "v"
			}
		}},
		{"nil bounds", func(x *Telemetry) { x.Histograms[0].Bounds = nil }},
		{"non-increasing bounds", func(x *Telemetry) { x.Histograms[0].Bounds = []float64{1, 1} }},
		{"infinite bound", func(x *Telemetry) { x.Histograms[0].Bounds = []float64{math.Inf(1), 2} }},
		{"bucket length", func(x *Telemetry) { x.Histograms[0].BucketCounts = []uint64{3} }},
		{"count mismatch", func(x *Telemetry) { x.Histograms[0].Count = 99 }},
		{"sum nan", func(x *Telemetry) { x.Histograms[0].Sum = math.NaN() }},
		{"bucket overflow", func(x *Telemetry) {
			x.Histograms[0].BucketCounts = []uint64{math.MaxUint64, 1, 0}
		}},
		{"duplicate histogram", func(x *Telemetry) { x.Histograms = append(x.Histograms, x.Histograms[0]) }},
		{"too many series", func(x *Telemetry) {
			x.Counters = nil
			for i := 0; i <= MaxTelemetrySeries; i++ {
				x.Counters = append(x.Counters, CounterDelta{Name: "m" + strings.Repeat("a", i+1)})
			}
		}},
		{"too many buckets", func(x *Telemetry) {
			x.Histograms[0].Bounds = make([]float64, MaxTelemetryHistogramBuckets+1)
			for i := range x.Histograms[0].Bounds {
				x.Histograms[0].Bounds[i] = float64(i)
			}
		}},
	}
	for _, tt := range tests {
		telemetry := validTelemetry()
		tt.mutate(telemetry)
		if err := telemetry.Validate(); !errors.Is(err, ErrInvalidTelemetry) {
			t.Errorf("%s: err = %v, want ErrInvalidTelemetry", tt.name, err)
		}
	}
}

func TestSeriesKeyIsLabelOrderIndependent(t *testing.T) {
	t.Parallel()
	a := seriesKey("m", map[string]string{"a": "1", "b": "2"})
	b := seriesKey("m", map[string]string{"b": "2", "a": "1"})
	if a != b {
		t.Fatal("series key must not depend on map order")
	}
	if seriesKey("m", nil) != "m" {
		t.Fatal("unlabeled series key must be the bare name")
	}
}
