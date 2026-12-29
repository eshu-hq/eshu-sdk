// SPDX-License-Identifier: MIT
// Copyright (c) 2025-2026 eshu-hq

// Package workflowv1 is the versioned workflow protocol shared by the
// eshu-workflow service and its callers in Eshu core.
//
// Protocol "workflow.v1" owns four route planes: the claim plane (collectors
// claim, check pacing, heartbeat, complete, release, or fail work; core pins
// a claim server-side before committing facts), the control plane (the
// coordinator creates runs, enqueues work items, reconciles collector
// instances and workflow runs, upserts completeness checkpoints, and reaps
// expired claims), the report plane (core pushes run progress the service may
// no longer read from core tables), and the read plane (run status, run
// lists, completeness, collector instances, queue-depth snapshots, and the
// coordinator status snapshot carrying every workflow-DB-owned status
// aggregate, all replacing direct table reads).
//
// The service holds its own database. Shared physical tables are not part
// of this contract: every cross-service read or write travels through one
// of the operations in [RouteTable].
//
// Closed string enums reject unknown members: adding a member is a major
// protocol change while any reader fails the read. CollectorKind stays an
// open identifier because collector families grow independently.
//
// The module depends only on the Go standard library and holds no CGO. It
// must never import Eshu core, eshu-workflow, sibling eshu-sdk modules, or
// any third-party package; depguard_test.go and
// scripts/ci/check-workflowv1-deps.sh enforce that boundary.
package workflowv1
