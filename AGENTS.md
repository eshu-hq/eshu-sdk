# SDK repository agent rules

Read this file and [CONTRIBUTING.md](CONTRIBUTING.md) before editing. This repository contains twelve independently versioned Go modules: nine with published GA tags, two unreleased `v0.1.0` candidates (`registry/` and `rulepack/`), and one alpha `v0.x` module, `reducer/` (see [ADR-0008](docs/decisions/ADR-0008-twelve-independent-modules.md)). Check the [compatibility policy](docs/compatibility.md) for current candidate availability and required qualification and deployment evidence; candidate publication alone does not establish consumer or production acceptance.

- Work on a named branch in an isolated worktree. Check `pwd` before writing and `git symbolic-ref -q HEAD` before committing.
- Use `rg` for text searches and `rg --files` for file discovery. Keep every tracked file under 500 lines. Do not add AI attribution.
- Use TDD: a bug fix starts with a failing regression; a new guard needs a seeded RED/GREEN check. Keep the checked-in schemas and fixtures aligned with the public wire contract.
- Keep `apicontract/`, `collector/`, `factschema/`, `otel/`, `parsercontract/`, `reducer/`, `registry/`, `rulepack/`, `runtimecontract/`, `terraformschema/`, `wirecontract/`, and `workflowv1/` as separate Go modules. Do not add a root module, workspace, or dependency on Eshu core internals (`otel/` depends only on sibling `collector` and `runtimecontract`; `reducer/` imports only the standard library and `runtimecontract/truth`, never `collector`, `rulepack`, or `registry`, and `scripts/ci/test-reducer-telemetry-parity.sh` must stay green when either `Telemetry` copy changes; `rulepack/` and `registry/` depend only on published sibling `factschema`, never vice versa; each module's dependency guard is default-deny for every other sibling; drop any temporary local `replace` directives and pin tagged sibling releases before tagging).
- Run the affected module's `GOWORK=off go test ./... -count=1` and `go vet ./...`. For factschema payload changes, run `go generate ./...` and inspect drift.
- Review source, tests, docs, secrets, and verification before handoff. Do not claim release or production acceptance without consumer and deployment proof.

The [provenance note](docs/provenance.md) records the source commit and directory mapping. The [release note](docs/release.md) lists acceptance work that remains.
