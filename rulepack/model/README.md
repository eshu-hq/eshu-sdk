# rulepack/model

`github.com/eshu-hq/eshu-sdk/rulepack/model` defines the shared correlation
candidate vocabulary: `CandidateState`, `RejectionReason`, `EvidenceAtom`,
`Candidate`, and `ConfidenceInRange`.

## Exported surface

- `CandidateState` — eight admission states: `CandidateStateAdmitted`,
  `CandidateStateRejected`, `CandidateStateProvisional`,
  `CandidateStateAmbiguous`, `CandidateStateMissingEvidence`,
  `CandidateStateConflict`, `CandidateStateStale`, `CandidateStateSuperseded`.
- `RejectionReason` — `RejectionReasonLowConfidence`,
  `RejectionReasonStructuralMismatch`, `RejectionReasonLostTieBreak`.
- `EvidenceAtom` and `Candidate` with strict `Validate()` checks.
- `ConfidenceInRange(float64) bool` — rejects `NaN`, `±Inf`, and values outside
  `[0, 1]`.

## Dependencies

Standard library only (`fmt`, `math`, `strings`).
