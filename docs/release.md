# Release and cutover checklist

## Releasing a module tag

CI creates and proves SDK tags; nobody pushes one by hand. A person with write
access opens Actions, chooses the `release` workflow, and runs it on `main`
(`.github/workflows/release.yml`) with:

| Input | Value |
| --- | --- |
| `module` | `apicontract`, `collector`, `collectorpack`, `factschema`, `otel`, `parsercontract`, `reducer`, `registry`, `rulepack`, `runtimecontract`, `terraformschema`, `wirecontract`, or `workflowv1` |
| `version` | the tag version, such as `v0.1.0-rc.11`; the tag is `<module>/<version>` |
| `commit` | the full 40-hex SHA of a commit already on `main` |
| `expect_file`, `expect_sha256` | optional pair: a file inside the module (repo-relative, starting with `<module>/`) and the SHA-256 it must have |

The workflow does not decide that a release is ready. The release ruling, the
`CHANGELOG.md` entry, and green CI on the commit are its inputs; consumer
qualification and deployed acceptance stay separate acts.

1. **verify** (read-only token). The commit is an ancestor of `origin/main`.
   The `ci-complete` check run owned by `github-actions` (the required check on
   `main`) concluded success on that exact SHA; the newest run decides. The
   module's `CHANGELOG.md` at that commit has a `## [<version without v>]`
   heading. The version is major 0 or 1 and `go.mod` declares exactly
   `github.com/eshu-hq/eshu-sdk/<module>`; major 2 or later is refused until the
   proof job supports a `/vN` module path, because Go serves the unsuffixed path
   at v0 and v1 only. Leading zeros are rejected. Neither a local nor a remote tag
   `<module>/<version>` exists. The module builds with `GOWORK=off`. If `expect_file` is given, it exists at the
   commit, is not inside a nested module, and has the expected SHA-256, so a wrong
   value stops the run here, before a tag exists. Each check prints as it passes.
2. **tag** (the only job with `contents: write`, in the `release`
   environment). It creates the lightweight tag at the verified SHA through the
   git refs API, which rejects an existing ref, then reads the ref back and
   requires the same SHA as a commit object, like the rc.8 to rc.10 tags. A ref
   that already points at the verified commit is accepted unchanged, so a rerun
   of this job after a failed read-back is safe; a ref anywhere else is refused.
3. **prove** (read-only token). A fresh consumer module with an empty module
   cache resolves the tag through `proxy.golang.org` with `GOWORK=off`, no
   `replace`, no go env file, and the public checksum database, retrying while
   the proxy catches up. The log records the tag's object SHA, the proxy's zip
   and `go.mod` checksums, the origin commit the proxy reports (the job fails
   unless it equals the verified commit), the consumer's `go.sum` lines, the
   optional file hash, and a successful `go vet`, build, and run of a program
   that imports the module. The log is uploaded as the artifact
   `release-proof-<module>-<version>` (90 days) and copied to the run summary.

A tag is immutable once published: never move or delete one, and fix forward
with the next version. If verify fails, no tag exists and the run can be started
again once the cause is fixed. If tag or prove fails after the tag exists (for
example the proxy is slow), re-run only the failed jobs from the run page;
starting a new run fails at verify because the tag exists. Two limits to know:
GitHub keeps one pending run per concurrency group, so a third dispatch for the
same module while one runs can silently drop the second; and a green
`ci-complete` does not by itself show every module lane ran on that SHA (a
skipped lane counts as success), so the build in verify is the per-SHA check.
The logic lives in `scripts/ci/release-*.sh`; `make shape` runs their self-tests
and the workflow-shape checks (`test-release-verify.sh`,
`test-release-tag-prove.sh`).

### What this does and does not protect

The jobs refuse to run from any ref but `main`. That stops an accidental
dispatch of an unedited copy from a branch; it is not a security boundary,
because a branch can edit the workflow file and drop the guard. The `release`
environment does not change that: its rules gate only jobs that reference it, so
an edited branch copy can drop `environment:` and keep `contents: write`. What
the environment gives is an approval step (required reviewers) and a
deployment-branch limit for runs of this workflow as merged on `main`.

Today no tag ruleset exists and no `release` environment is configured, so
anyone with write access can already push a tag directly: this workflow adds an
audited path that verifies and proves each tag, not a new barrier. Only a tag
ruleset restricting who can create `*/v*` tags, or narrower write access, limits
who can create tags. Recommended:

- Create the `release` environment **before the first run** (Settings,
  Environments), limit its deployment branches to `main`, and optionally add
  required reviewers so the tag job waits for approval. A run that names an
  environment that does not exist creates it without protection.
- Add a tag ruleset restricting creation of `*/v*` tags if hand-pushed tags
  should be blocked; whether the Actions token needs to be a bypass actor for it
  has not been checked.

## Historical module release notes

All nine GA SDK modules were published through the `release` workflow described
above, including the earlier GA tags (`apicontract/v0.1.1` deprecated,
`collector/v0.4.1`, `factschema/v0.2.0`, `parsercontract/v0.1.0`,
`runtimecontract/v0.3.1`, `terraformschema/v0.1.0`, and `wirecontract/v0.3.0`)
as well as subsequent releases (`workflowv1/v0.1.0`, `otel/v0.1.0`, and
`workflowv1/v0.1.1`, alongside later `collector`, `factschema`, and
`runtimecontract` tags). See [compatibility.md](compatibility.md) for current
published tags and each module's `CHANGELOG.md` for release-by-release changes.

Key release workflow notes per module:

- **`terraformschema`:** Pass `expect_file=terraformschema/schemas/index.json`
  with its SHA-256 at the target commit to pin the bundle manifest. Bundle
  refreshes arrive from `.github/workflows/refresh-terraform-schemas.yml`; each
  refresh needs a `CHANGELOG.md` entry and its own minor or patch tag.
- **`collector`:** Historical in-tree `[0.1.0]` and `[0.2.0]` changelog
  headings are labeled `[0.1.0 in-tree]` and `[0.2.0 in-tree]` so the verifier
  only matches standalone SDK version headings.
- **`reducer`:** An alpha `v0.x` module in the release allowlist
  (`scripts/ci/release-lib.sh` and the `release.yml` module choice). The first
  tag is `reducer/v0.1.0`; its `## [0.1.0]` changelog entry must already be on
  `main` at the release commit. It carries `reducer-sdk/v1alpha1`, which no core
  host has accepted, so a tag is a published candidate and not acceptance.
- **`collectorpack`:** A prepared `v0.1.0` candidate in the release allowlist.
  The first tag is `collectorpack/v0.1.0`; its `## [0.1.0]` changelog entry
  must already be on `main` at the release commit. It pins published
  `collector/v0.6.3` and `factschema/v0.4.0`. A tag is a published candidate
  and not consumer or production acceptance.
- **`factschema`:** When a release changes multiple schemas, pass the newest
  schema file as `expect_file` and verify any additional schema digests and
  `fixturepack` copies match before dispatching the workflow.
- **Consumer qualification and deployed acceptance:** Always remain separate
  acts verified in each consumer repository (`eshu`, `eshu-api`, `eshu-mcp`,
  `eshu-cli`, `eshu-parser`, `eshu-workflow`, and extracted collectors) with
  exact version pins, `GOWORK=off`, and no `replace` directives.

## Consumer qualification and cutover checklist

1. Confirm an independently reviewed mapping of schemas, fixtures, public APIs,
   and decoder bindings in the core
   [SDK compatibility matrix](https://github.com/eshu-hq/eshu/blob/main/docs/public/extend/sdk-compatibility.md).
2. Run standalone module CI (`make ci`) and verify the module's `CHANGELOG.md`
   carries the target version heading before running the `release` workflow.
3. From a fresh external consumer, resolve each exact published version with
   `GOWORK=off`, no `replace`, and no `@latest`. The workflow's `prove` job
   records proxy checksums, the tag origin SHA, and a successful build.
   Tag availability alone does not establish consumer or production acceptance.
4. Migrate consumers to exact published versions and run their contract and
   runtime gates. Callers supplying `conformance.Request.CoreFacts` must derive
   fresh, authoritative grant coverage, expiry/revocation, scope, version,
   reducer phases, and payload schemas; the SDK cannot qualify a reserved-kind
   collector on its own.
5. Validate the designated deployment and rehearse rollback without overlapping
   producer authority or lost facts. Mark a pair deployed only with matching
   runtime, reducer, graph, API, MCP, retry, and operator evidence.

Provider request/result budgets require representative qualification. A local
synthetic command test is not release, provider, or deployed acceptance.
