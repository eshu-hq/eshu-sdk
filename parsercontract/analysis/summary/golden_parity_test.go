// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

package summary

import (
	"encoding/json"
	"testing"
)

// TestGoldenParityCore4cf1194e9b pins the byte-identical content-version and
// snapshot JSON encoding against Eshu core commit 4cf1194e9b (P1.2). Any drift
// in structural hashing, SCC-external version hashing, or Snapshot JSON shape
// breaks persisted summary compatibility across eshu-parser and Eshu core.
func TestGoldenParityCore4cf1194e9b(t *testing.T) {
	t.Parallel()

	entry := NewFunctionID("repo-a", "pkg/api", "", "Handler")
	helper := NewFunctionID("repo-a", "pkg/svc", "Svc", "Helper")
	cycleA := NewFunctionID("repo-b", "pkg/rec", "", "CycleA")
	cycleB := NewFunctionID("repo-b", "pkg/rec", "", "CycleB")

	store := NewStore()
	store.Upsert(map[FunctionID]Effects{
		entry: {
			ParamToReturn:  []int{0},
			ParamToSink:    []ParamSink{{Param: 1, SinkKind: "sql.exec"}},
			SourceToReturn: []string{"http.query"},
			ParamToCallArg: []CallArgFlow{{Callee: helper, Param: 0, Arg: 0}},
		},
		helper: {
			ParamToReturn:  []int{0, 2},
			ParamToCallArg: []CallArgFlow{{Callee: cycleA, Param: 0, Arg: 0}},
		},
		cycleA: {
			ParamToReturn:  []int{0},
			ParamToCallArg: []CallArgFlow{{Callee: cycleB, Param: 0, Arg: 0}},
		},
		cycleB: {
			ParamToSink:    []ParamSink{{Param: 0, SinkKind: "os.exec"}},
			ParamToCallArg: []CallArgFlow{{Callee: cycleA, Param: 0, Arg: 0}},
		},
	})

	const wantSnapshotJSON = `{"functions":[{"id":"repo-a\u001fpkg/api\u001f\u001fHandler","effects":{"ParamToReturn":[0],"ParamToSink":[{"Param":1,"SinkKind":"sql.exec"}],"SourceToReturn":["http.query"],"ParamToCallArg":[{"Callee":"repo-a\u001fpkg/svc\u001fSvc\u001fHelper","Param":0,"Arg":0}]},"version":"e3e65133924ba8bf8faed9103ed036f98464b85f4ccc09c9f062716f052a529d"},{"id":"repo-a\u001fpkg/svc\u001fSvc\u001fHelper","effects":{"ParamToReturn":[0,2],"ParamToSink":null,"SourceToReturn":null,"ParamToCallArg":[{"Callee":"repo-b\u001fpkg/rec\u001f\u001fCycleA","Param":0,"Arg":0}]},"version":"67d9bcb2766da11c9a990ed6b29216b788c0c13c350a9c266e3db263df3441fb"},{"id":"repo-b\u001fpkg/rec\u001f\u001fCycleA","effects":{"ParamToReturn":[0],"ParamToSink":null,"SourceToReturn":null,"ParamToCallArg":[{"Callee":"repo-b\u001fpkg/rec\u001f\u001fCycleB","Param":0,"Arg":0}]},"version":"b51ed37c0f2e0efe2dc0d936322dcb5b96325ceecde666c949e7e017901534ef"},{"id":"repo-b\u001fpkg/rec\u001f\u001fCycleB","effects":{"ParamToReturn":null,"ParamToSink":[{"Param":0,"SinkKind":"os.exec"}],"SourceToReturn":null,"ParamToCallArg":[{"Callee":"repo-b\u001fpkg/rec\u001f\u001fCycleA","Param":0,"Arg":0}]},"version":"7996f9233041b449bc3c40106d8f299868060ebc157deb8e0f1d5751c17d4fed"}]}`

	got, err := json.Marshal(store.Snapshot())
	if err != nil {
		t.Fatalf("json.Marshal(Snapshot): %v", err)
	}
	if string(got) != wantSnapshotJSON {
		t.Fatalf("Snapshot JSON drifted from core 4cf1194e9b:\ngot:  %s\nwant: %s", got, wantSnapshotJSON)
	}
}
