# Changelog

This file records the `github.com/eshu-hq/eshu-sdk/workflowv1` module path.
It starts an independent version line; there is no prior tag for this path.
Candidate entries describe source changes; tag publication and production
consumer support are separate states.

## [Unreleased]

## [0.1.1] - 2026-12-30

- Minor-additive read-plane operation `CoordinatorStatusSnapshot`
  (`OpCoordinatorStatusSnapshot`, `POST /workflow.v1/CoordinatorStatusSnapshot`,
  route table 21 → 22) so `eshu-workflow` serves every workflow-DB-owned
  coordinator status aggregate over HTTP and Eshu core never reads the
  workflow database directly. New DTOs with strict `.Validate()` checks
  (non-negative counts, finite non-negative ages, valid collector kinds,
  non-zero `as_of`): `CoordinatorStatusSnapshotRequest` (optional
  recent-failure window, default `DefaultRecentFailureWindowSeconds` = 1800,
  plus per-instance `TerminalFailureCutoff` entries),
  `CoordinatorStatusSnapshot`, `NamedCount`, `CoordinatorRecentFailures`,
  `CollectorBackpressureRow`, `UnresolvedTerminalFailure` (core applies its
  terminal-failure acknowledgements against these rows client-side),
  `RegistryCollectorWorkCounts`, and `RegistryMetadataEcosystemCounts`.

## [0.1.0] - 2026-12-28

Initial pure-Go, stdlib-only `workflow.v1` protocol contract module
(ADR-0005), promoted verbatim from `github.com/eshu-hq/eshu-workflow/workflowv1`
(`7ee248ba2cfc50c67ac5d53e5a0975f2afdb5c0e`) so Eshu core and `eshu-workflow`
share one leaf contract module without core importing the `eshu-workflow`
service repository.

- Protocol identity and version negotiation: `ProtocolName` (`"workflow.v1"`),
  `ProtocolVersion` (`1`), `VersionHeader` (`"Workflow-Protocol-Version"`),
  `Supported`, and `CheckVersion`.
- Full 21-operation `RouteTable` and `RouteFor` across the claim (9), control
  (6), report (1), and read (5) planes (`POST /workflow.v1/<Operation>`),
  plus coded `ProtocolError` and `ErrorEnvelope` HTTP status mapping (`400`,
  `404`, `409`, `429`, `500`).
- Durable workflow domain records and closed/open vocabularies with strict
  `.Validate()` checks: `CollectorKind` (open, non-blank), `TriggerKind`,
  `RunStatus` (`AllRunStatuses`, `IsTerminal`), `WorkItemStatus`,
  `ClaimStatus`, `CollectorMode`, `Run`, `RunSummary`, `WorkItem`, `Claim`,
  `DesiredCollectorInstance`, `CollectorInstance`, `CompletenessState`,
  `RunAdmission`, `ClaimQuota`, and `QuotaAssignment`.
- Claim, commit, control, report, and read request/response envelopes and
  validators, including the all-or-none tenant boundary check, commit payload
  bounds (`MaxCommitResultBytes` = 4 MiB, `MaxCommitBodyBytes` = 4 MiB +
  64 KiB), and default lease/heartbeat/reap/retry budgets.
- Pure hysteresis claim-pacing evaluator (`ClaimPacingConfig`,
  `ClaimPacingDepths`, `ClaimPacingLatch`, `ClaimPacingDecision`,
  `ClaimPacingDeferral`, `DecideClaimPacing`) and deterministic weighted
  round-robin family fairness scheduler (`FamilyFairnessScheduler`,
  `FairnessCandidatesFromCollectorInstances`).
- Production and test dependency guards (`boundary_test.go`,
  `depguard_test.go`, `scripts/ci/check-workflowv1-deps.sh`, and seeded
  RED/GREEN `scripts/ci/test-workflowv1-depguard.sh`) enforcing a stdlib-only,
  `CGO_ENABLED=0` closure with zero Eshu core, `eshu-workflow`, sibling
  `eshu-sdk`, or third-party imports.

## [0.1.0-rc.1] - Prepared (unpublished)

- Release candidate carrying the initial `workflowv1` promotion listed under
  `0.1.0` above for consumer qualification across `eshu-workflow` and Eshu
  core.
