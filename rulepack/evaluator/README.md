# rulepack/evaluator

`github.com/eshu-hq/eshu-sdk/rulepack/evaluator` executes a `correlation-pack/v1`
pack over normalized facts and returns deterministic admission decisions and
write intents. It owns no storage and performs no I/O.

## Exported surface

- `Evaluate(rulepack.Pack, []Fact) (Result, error)`
- `EvaluateForScope(rulepack.Pack, targetScopeID string, []Fact) (Result, error)`
- Types: `Fact`, `Decision`, `Intent` (composite edge endpoints in
  `FromKeys`/`ToKeys`), `IntentKind`, `Stats`, `Result`
- Reason codes: `ReasonNoMatch`, `ReasonKeyUnresolved`, `ReasonForEachOverflow`,
  `ReasonIndexAmbiguous`, `ReasonMaxMatches`, `ReasonStaleEvidence`,
  `ReasonPredicateFalse`, `ReasonPredicateUnknown`, `ReasonLowConfidence`,
  `ReasonBelowThreshold`, `ReasonGroupUnresolved`, `ReasonTiedConfidence`,
  `ReasonCompetingAdmitted`, `ReasonOutranked`, `ReasonOutputUnresolved`,
  `ReasonAdmitted`
- Errors: `ErrInvalidFact`, `ErrInputLimit`, `ErrIntentLimit`,
  `ErrIntentCollision`

## Dependencies

Depends only on `rulepack`, `rulepack/model`, `factschema/identity`, and the
Go standard library.
