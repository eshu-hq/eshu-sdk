# Changelog

This file records the `github.com/eshu-hq/eshu-sdk/collectorpack` module path.
It starts an independent version line; there is no prior tag for this path.
Candidate entries describe source changes; tag publication and production
consumer support are separate states.

## [Unreleased]

## [0.1.0] - 2027-01-02

First candidate of the `collector-pack/v1` declarative HTTP collector
contract (eshu-hq/eshu#13849).

- `collectorpack`: typed `Pack` document with strict YAML decoding (known
  fields, single document) and strict JSON decoding (unknown fields,
  duplicate or case-mismatched keys, and trailing values are rejected).
  Adds `Pack.Normalized` defaults, a canonical `sha256:` `Pack.Digest`, and
  `Pack.Validate`, which checks:
  - the SSRF host allowlist, using `collector/transport.NewSSRFPolicy`
  - environment-variable-only auth names: `none`, `bearer`, `basic`,
    `header`, and `headers`, plus an optional `tenant_header`
  - required hard-capped `limits`
  - `GET` or JSON `POST` endpoints with `json` or `yaml` responses and
    optional status or error envelopes
  - `none`, `page`, `offset`, `cursor`, and `next_link` pagination
  - `scope_cursor`, `lookup_cache`, one-level acyclic `fanout`, and
    per-status `degrade` rules
  - the closed template variables
  - mapping kinds that exist in `factschema.SchemaBytes`
  - the closed transform and three-valued predicate sets

  Ships the embedded `schema/collector-pack.v1.schema.json`, which a
  reflection test pins to the Go types.
- `collectorpack/engine`: `Run` and `ToCollectorFacts`. Credentials come only
  from an injected `EnvLookup`. The engine covers:
  - repeated query parameters, window and cursor templates, and JSON `POST`
    bodies with a body cursor
  - JSON and YAML decoding, with envelope and GraphQL error checks that fail
    closed
  - degrade rules applied before retries, with `Retry-After` clamped
  - all five pagination modes, with duplicate-cursor and cross-origin-link
    stops
  - `max_pages`, `max_response_bytes`, and `max_facts` bounds
  - scope cursor watermarks, static lookup caches, and a bounded fan-out
    worker pool with a path-ID guard and a deadline cutoff
  - closed transforms, including RE2 `scrub_pii`, `sanitize_url`,
    `stable_id`, and `sha256`
  - share-safe and schema checks on every payload, a leak scan over facts,
    warnings, the cursor, and errors for every non-empty `EnvLookup` value
    (including an env-sourced `tenant_header`), and deterministic output
    ordering
  - bounded (1 MiB) response-body draining before close on every path
- `collectorpack/conformance`: a Docker-free six-cell suite
  (`schema-validation`, `positive-emission`, `negative-suppression`,
  `redaction-and-secret-safety`, `determinism`, `pagination-and-bounds`)
  that replays recorded HTTP cassettes. Also adds `ParseShard`, `Cells`,
  `ReadCorpus`, a single-pack mode, and offline PagerDuty-shaped and
  Loki-shaped example packs.
