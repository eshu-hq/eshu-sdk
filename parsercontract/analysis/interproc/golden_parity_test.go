// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package interproc

import (
	"encoding/json"
	"testing"
)

// TestGoldenParityCore4cf1194e9b pins byte-identical Solve and SolvePartitioned
// outputs against Eshu core commit 4cf1194e9b (P1.2).
func TestGoldenParityCore4cf1194e9b(t *testing.T) {
	t.Parallel()

	program := Program{
		Sources: []Source{
			{Port: Port{Func: "repo-a:handler", Slot: Slot{Kind: SlotParam, Index: 0}}, Kind: "http.query", Label: "req.q"},
			{Port: Port{Func: "repo-b:worker", Slot: Slot{Kind: SlotNamed, Name: "payload"}}, Kind: "queue.msg", Label: "msg"},
		},
		Edges: []Edge{
			{From: Port{Func: "repo-a:handler", Slot: Slot{Kind: SlotParam, Index: 0}}, To: Port{Func: "repo-a:helper", Slot: Slot{Kind: SlotParam, Index: 0}}},
			{From: Port{Func: "repo-a:helper", Slot: Slot{Kind: SlotParam, Index: 0}}, To: Port{Func: "repo-a:helper", Slot: Slot{Kind: SlotReturn}}},
			{From: Port{Func: "repo-a:helper", Slot: Slot{Kind: SlotReturn}}, To: Port{Func: "repo-a:db", Slot: Slot{Kind: SlotParam, Index: 0}}},
			{From: Port{Func: "repo-b:worker", Slot: Slot{Kind: SlotNamed, Name: "payload"}}, To: Port{Func: "repo-b:clean", Slot: Slot{Kind: SlotParam, Index: 0}}},
			{From: Port{Func: "repo-b:clean", Slot: Slot{Kind: SlotParam, Index: 0}}, To: Port{Func: "repo-b:sink", Slot: Slot{Kind: SlotParam, Index: 0}}},
		},
		Sanitizers: []Sanitizer{
			{Port: Port{Func: "repo-b:clean", Slot: Slot{Kind: SlotParam, Index: 0}}, Neutralizes: []string{"sql.exec"}},
		},
		Sinks: []Sink{
			{Port: Port{Func: "repo-a:db", Slot: Slot{Kind: SlotParam, Index: 0}}, Kind: "sql.exec", Label: "db.Query", Cloud: true},
			{Port: Port{Func: "repo-b:sink", Slot: Slot{Kind: SlotParam, Index: 0}}, Kind: "sql.exec", Label: "db.Exec"},
			{Port: Port{Func: "repo-b:sink", Slot: Slot{Kind: SlotParam, Index: 0}}, Kind: "os.exec", Label: "exec.Command"},
		},
	}

	const wantResultJSON = `{"Findings":[{"SourceFunc":"repo-a:handler","SourceKind":"http.query","SourceLabel":"req.q","SinkFunc":"repo-a:db","SinkKind":"sql.exec","SinkLabel":"db.Query","SinkPort":{"Func":"repo-a:db","Slot":{"Kind":0,"Index":0,"Name":""}},"Cloud":true,"Neutralized":null,"Confidence":0.6,"Trail":[{"Func":"repo-a:handler","Slot":{"Kind":0,"Index":0,"Name":""}},{"Func":"repo-a:helper","Slot":{"Kind":0,"Index":0,"Name":""}},{"Func":"repo-a:helper","Slot":{"Kind":1,"Index":0,"Name":""}},{"Func":"repo-a:db","Slot":{"Kind":0,"Index":0,"Name":""}}],"TrailTruncated":false},{"SourceFunc":"repo-b:worker","SourceKind":"queue.msg","SourceLabel":"msg","SinkFunc":"repo-b:sink","SinkKind":"os.exec","SinkLabel":"exec.Command","SinkPort":{"Func":"repo-b:sink","Slot":{"Kind":0,"Index":0,"Name":""}},"Cloud":false,"Neutralized":["sql.exec"],"Confidence":0.6,"Trail":[{"Func":"repo-b:worker","Slot":{"Kind":2,"Index":0,"Name":"payload"}},{"Func":"repo-b:clean","Slot":{"Kind":0,"Index":0,"Name":""}},{"Func":"repo-b:sink","Slot":{"Kind":0,"Index":0,"Name":""}}],"TrailTruncated":false}],"Overflow":0}`

	for name, res := range map[string]Result{
		"Solve":            Solve(program, DefaultLimits()),
		"SolvePartitioned": SolvePartitioned(program, DefaultLimits()),
	} {
		got, err := json.Marshal(res)
		if err != nil {
			t.Fatalf("json.Marshal(%s): %v", name, err)
		}
		if string(got) != wantResultJSON {
			t.Fatalf("%s drifted from core 4cf1194e9b:\ngot:  %s\nwant: %s", name, got, wantResultJSON)
		}
	}
}
