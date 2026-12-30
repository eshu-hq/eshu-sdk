# Workflow Protocol v1 Module

This module publishes the versioned `workflow.v1` HTTP/JSON protocol contract
shared by [`eshu-workflow`](https://github.com/eshu-hq/eshu-workflow)
(`claim-plane` and `workflow-coordinator`) and its callers in
[Eshu core](https://github.com/eshu-hq/eshu)
([ADR-0005](../docs/decisions/ADR-0005-eight-independent-ga-modules.md)).

Promoted from `github.com/eshu-hq/eshu-workflow/workflowv1` at commit
`7ee248ba2cfc50c67ac5d53e5a0975f2afdb5c0e` so both Eshu core and
`eshu-workflow` import one stdlib-only contract module instead of Eshu core
depending on the `eshu-workflow` service module.

It depends only on the Go standard library and builds with `CGO_ENABLED=0`.
The dependency guards ([`boundary_test.go`](boundary_test.go),
[`depguard_test.go`](depguard_test.go), and
[`scripts/ci/check-workflowv1-deps.sh`](../scripts/ci/check-workflowv1-deps.sh))
forbid Eshu core, `eshu-workflow` and companion service repositories, sibling
`eshu-sdk` modules, tree-sitter, `hashicorp/hcl`, `go-cty`, storage/runtime
clients, and every third-party package.

## Compatibility

- Go module path: `github.com/eshu-hq/eshu-sdk/workflowv1`
- Tag prefix: `workflowv1/vX.Y.Z`
- Latest published tag: `workflowv1/v0.1.1` (see
  [CHANGELOG.md](CHANGELOG.md) and
  [docs/compatibility.md](../docs/compatibility.md))
- Wire protocol identity: `ProtocolName = "workflow.v1"`,
  `ProtocolVersion = 1`, `VersionHeader = "Workflow-Protocol-Version"`

Adding a member to a closed string enum (`TriggerKind`, `RunStatus`,
`WorkItemStatus`, `ClaimStatus`, `CollectorMode`, `ClaimPacingSignal`) is a
major protocol change while any reader rejects unknown members.
`CollectorKind` stays open (never blank) so collector families grow without a
protocol major bump.

## Protocol planes and routes

Every operation in `RouteTable` is a `POST /workflow.v1/<Operation>` endpoint
with a JSON body (`RouteFor` resolves an `Operation` to its `Route`):

| Plane | Operations | Purpose |
| --- | --- | --- |
| Claim (9) | `ClaimNext`, `CheckClaimPacing`, `HeartbeatClaim`, `CompleteClaim`, `ReleaseClaim`, `FailClaimRetryable`, `FailClaimTerminal`, `ValidateAndPinClaimForCommit`, `CommitClaimFacts` | Lease out work items, extend or settle claims by fencing token, pin a claim across fact commit, and pass bounded commit envelopes (`MaxCommitResultBytes` = 4 MiB, `MaxCommitBodyBytes` = 4 MiB + 64 KiB) to core |
| Control (6) | `CreateRun`, `EnqueueWorkItems`, `ReconcileCollectorInstances`, `UpsertCompletenessStates`, `ReconcileWorkflowRuns`, `ReapExpiredClaims` | Coordinator seams for admitting runs and idempotent work-item batches, reconciling desired collector instances and drained runs, recording completeness checkpoints, and expiring stale claims |
| Report (1) | `ReportRunProgress` | Core pushes per-family work-item, published-phase, factless-completed, and terminal-dead-letter counts so `eshu-workflow` never reads core tables |
| Read (6) | `GetRunStatus`, `ListRuns`, `GetRunCompleteness`, `ListCollectorInstances`, `QueueDepthSnapshot`, `CoordinatorStatusSnapshot` | Status, completeness, instance, queue-depth, and coordinator-status aggregate reads replacing direct table queries |

## Surface summary

- **Domain records and validators:** `Run`, `RunSummary`, `WorkItem`, `Claim`,
  `DesiredCollectorInstance`, `CollectorInstance`, `CompletenessState`,
  `RunAdmission`, `ClaimQuota`, `QuotaAssignment`, and all closed/open status
  and mode enums (`AllRunStatuses`, `RunStatus.IsTerminal`).
- **Claim, commit, control, report, and read DTOs:** typed request and
  response structs with `.Validate()` methods enforcing non-blank identifiers,
  non-zero timestamps, all-or-none tenant tuples, positive fencing tokens and
  leases, HTTP status bounds, and byte caps. The coordinator status
  snapshot (`CoordinatorStatusSnapshotRequest`, `TerminalFailureCutoff`,
  `CoordinatorStatusSnapshot`, `CoordinatorRecentFailures`, `NamedCount`,
  `CollectorBackpressureRow`, `UnresolvedTerminalFailure`,
  `RegistryCollectorWorkCounts`, `RegistryMetadataEcosystemCounts`) carries
  every workflow-DB-owned status aggregate in one read so core never reads
  the workflow database directly.
- **Protocol errors and version header:** `ProtocolError`, `ErrorEnvelope`,
  `CheckVersion`, `Supported`, and stable error codes (`CodeInvalid`,
  `CodeNotFound`, `CodeClaimConflict`, `CodeStaleFence`, `CodeLeaseExpired`,
  `CodePaced`, `CodeVersionMismatch`) with deterministic HTTP status mapping.
- **Pure scheduling and pacing logic:** `DecideClaimPacing` (per-domain and
  global high/low watermark hysteresis with `Stuck` detection),
  `ClaimPacingConfig`, `ClaimPacingDeferral`, `FamilyFairnessScheduler`
  (deterministic weighted round-robin across families and instances),
  `FairnessCandidatesFromCollectorInstances`, and default lease/reap/retry
  budgets (`DefaultClaimLeaseTTL`, `DefaultHeartbeatInterval`,
  `DefaultReapInterval`, `DefaultExpiredClaimLimit`,
  `DefaultExpiredClaimRequeueDelay`, `DefaultClaimMaxAttempts`).

## What stays out

- HTTP client and server handlers, Postgres storage and migrations, and the
  `claim-plane` and `workflow-coordinator` binaries: owned by
  `github.com/eshu-hq/eshu-workflow`.
- Tenant/producer grant decisions, fact-envelope admission, reducer queues,
  and graph projection: owned by Eshu core.
