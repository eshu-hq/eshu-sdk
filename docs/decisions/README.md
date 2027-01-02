# Decisions

Architecture decision records (ADRs) for eshu-sdk. An ADR captures one
decision, why we made it, and what it costs us — so future readers
don't have to re-derive it from code.

## Format

One file per decision: `ADR-NNNN-short-title.md`, numbered in order.
Each ADR uses these sections:

- **Status** — proposed, accepted, superseded (link the replacement).
- **Context** — the forces at play, in plain language.
- **Decision** — what we chose.
- **Consequences** — what gets easier, what gets harder.

Keep it short. Link to code and docs instead of restating them.

## Index

| ADR | Decision | Status |
| --- | --- | --- |
| [ADR-0001](ADR-0001-three-independent-modules.md) | Three independent Go modules; no root module, no Eshu core import | superseded by [ADR-0002](ADR-0002-five-independent-ga-modules.md) |
| [ADR-0002](ADR-0002-five-independent-ga-modules.md) | Five independent GA Go modules; no root module, no Eshu core import | superseded by [ADR-0003](ADR-0003-six-independent-ga-modules.md) |
| [ADR-0003](ADR-0003-six-independent-ga-modules.md) | Six independent GA Go modules, adding `parsercontract` | superseded by [ADR-0004](ADR-0004-seven-independent-ga-modules.md) |
| [ADR-0004](ADR-0004-seven-independent-ga-modules.md) | Seven independent GA Go modules, adding `terraformschema` | superseded by [ADR-0005](ADR-0005-eight-independent-ga-modules.md) |
| [ADR-0005](ADR-0005-eight-independent-ga-modules.md) | Eight independent GA Go modules, promoting `workflowv1` | superseded by [ADR-0006](ADR-0006-nine-independent-ga-modules.md) |
| [ADR-0006](ADR-0006-nine-independent-ga-modules.md) | Nine independent GA Go modules, adding `otel` | superseded by [ADR-0007](ADR-0007-eleven-independent-modules.md) |
| [ADR-0007](ADR-0007-eleven-independent-modules.md) | Eleven independent Go modules, adding `rulepack` and `registry` | superseded by [ADR-0008](ADR-0008-twelve-independent-modules.md) |
| [ADR-0008](ADR-0008-twelve-independent-modules.md) | Twelve independent Go modules, adding the alpha `reducer` | superseded by [ADR-0009](ADR-0009-thirteen-independent-modules.md) |
| [ADR-0009](ADR-0009-thirteen-independent-modules.md) | Thirteen independent Go modules, adding `collectorpack` | accepted |
