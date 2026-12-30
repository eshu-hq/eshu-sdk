# Changelog

This file preserves the release history of the original in-tree
`github.com/eshu-hq/eshu/sdk/go/factschema` module in Eshu. The `[0.1.0]`
and `[0.2.0]` entries and tags below belong to that original path and
repository. The new `github.com/eshu-hq/eshu-sdk/factschema` path starts an
independent version line. Candidate entries describe source changes; tag
publication and production consumer support are separate states. Check Git tags and
the Go proxy for current availability. See the
[compatibility policy](../docs/compatibility.md).

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).
Per-fact-kind payload schemas follow the breaking-change policy in
[Contract System v1 §5](https://github.com/eshu-hq/eshu/blob/eb62fa3056/docs/internal/design/contract-system-v1.md#5-versioning-and-compatibility-policy):
removing or renaming a field, narrowing a field's type, or changing a stable
key's derivation is a major bump with a decode shim in the same change; an
additive optional field is a minor bump; docs-only is a patch. The **module**
version tracks the highest bump any fact kind needed in that release. See
[SDK Compatibility](https://github.com/eshu-hq/eshu/blob/eb62fa3056/docs/public/extend/sdk-compatibility.md) for how
this module version lines up with core Eshu releases and fixture-pack pins.

Tags for the new module use the Go subdirectory-module format after separate release approval:
`factschema/vX.Y.Z`. The fixture pack
(`factschema/fixturepack`) ships inside this module and has no separate
version — pinning this module pins the fixture pack too.

## [Unreleased]

## [0.4.0] - 2026-12-30

### Added

- New `factschema/docfacts` package hoisting the documentation-fact helpers the document-import and media-import collectors each carried internally: `DocumentFactKind` (`1.0.0`) / `SectionFactKind` (`1.1.0`), a typed `SourceConfidence` with `ValidSourceConfidence`, `DocumentPayload` / `SectionPayload` with `OwnerRef` and `ACLSummary` aliased to `documentation/v1`, `DocumentStableID` / `SectionStableID` / `StableID` over `factschema/identity`, `EncodeDocument` / `EncodeSection` in JSON-round-trip shape, and a collector-neutral `Ref` / `Envelope`. `SDKFactFromEnvelope` stays local to each collector so this module never imports `eshu-sdk/collector`; `factschema/go.mod` unchanged; golden tests pin stable IDs and encoded payloads to both collectors' current outputs. Refs eshu-hq/eshu-sdk#190.

## [0.3.0] - 2026-12-28

Additive minor release on schema major 1: `kubernetes_live.gitops_application`
gains optional multi-source and named-destination fields, so payloads from
older producers decode unchanged.

### Added

- `kuberneteslive/v1` adds `GitOpsSource` (`repo_url`, `path`, `chart`,
  `target_revision`, `ref`) and four optional fields on `GitOpsApplication`:
  `sources`, `source_repo_urls`, `destination_name`, and
  `destination_cluster_id`. Regenerated
  `kubernetes_live.gitops_application.v1` JSON Schema and fixture-pack copy;
  legacy single-source payloads without the new fields still decode and
  validate.

## [0.2.0] - Prepared (unpublished)

### Added

- `packageidentity`: hoist canonical package identity normalization from Eshu
  core (`go/internal/packageidentity`, stdlib-only, zero `factschema` root or
  external imports), including ASCII-only folding (`LowerASCII`,
  `ContainsNonASCII`, `NormalizePyPIName`), OS distro aliases, `DefaultRegistry`,
  `PackageIDFromPURL`, `ConsumptionKeys*`, `Manifest*`, `Swift*`, `Visibility`,
  and the pre-#9584 ASCII key golden tests (eshu-hq/eshu-sdk#156).

### Changed

- Rename Go package path `factschema/ref_overlay/v1` to
  `factschema/refoverlay/v1` (pre-v1 Go naming cleanup; eshu-hq/eshu-sdk#156).
  Wire fact kinds (`ref_overlay.branch_observation`, `config_key_divergence`),
  schema filenames, and JSON Schema `$id` values are unchanged.

### Fixed

- Update stale AWS SSM doc comments in `aws/v1/ssm_host_application.go` and
  `aws/v1/ssm_host_platform.go` to cite `eshu-collector-aws-cloud` instead of
  the collector SDK module.

## [0.1.0] - 2026-12-24

Published stable (non-RC) tag `factschema/v0.1.0` at commit `2ed3d06` (PR #153).
Tag publication does not by itself claim consumer qualification or deployed
acceptance (see [compatibility](../docs/compatibility.md)).

It promotes the `0.1.0-rc.30` payload set: no payload schema, stable-key, or fixture-data change since
`0.1.0-rc.30`; source changes since are doc comments, `CONTRIBUTING.md`, and runnable examples. Consumers pinned to an `rc` tag keep working; the stable tag only removes the prerelease
marker so satellites can share one non-RC pin (eshu-hq/eshu-sdk#144).

## [0.1.0-rc.30] - 2026-12-20

Additive minor release on schema major 1: publishes `aws_ssm_host_application` and
`aws_ssm_host_platform` ported from core at `4d6393b91e` (eshu-hq/eshu-sdk#90)
and populates `DecodeError.Field` on four field-level validator helpers (Refs eshu-hq/eshu#12437).

### Added

- `aws/v1` adds `aws_ssm_host_application` (`SSMHostApplication`, `FactKindSSMHostApplication`,
  `Decode/EncodeSSMHostApplication`, `SSMHostApplicationStableKey`) and `aws_ssm_host_platform`
  (`SSMHostPlatform`, `FactKindSSMHostPlatform`, `Decode/EncodeSSMHostPlatform`,
  `SSMHostPlatformStableKey`) at schema `1.0.0` (eshu-hq/eshu-sdk#90, core eshu-hq/eshu#9556),
  plus schemas and fixtures.

### Fixed

- Populate `DecodeError.Field` in `invalidFieldDecodeError`, `decodePayloadFieldError`,
  `invalidSecurityFindingFieldError`, and `DecodeAWSServiceAttempt` `outcome` validation;
  format `DecodeError.Error` as `: invalid field` when `Err != nil` (Refs eshu-hq/eshu#12437).

## [0.1.0-rc.29] - 2026-12-20

Additive minor release on schema major 1: adds `security_alert.scanning_coverage`
(Refs eshu-hq/eshu#13065).

### Added

- `securityalert/v1` adds `security_alert.scanning_coverage` (`ScanningCoverage`,
  `FactKindSecurityAlertScanningCoverage`, `Decode/EncodeSecurityAlertScanningCoverage`)
  at schema `1.0.0` (Refs eshu-hq/eshu#13065): flat metadata-only per-`(alert_kind, provider)`
  completeness verdict with closed-world root keys and closed enums on `alert_kind` and
  `collection_coverage_state`, plus schemas and fixtures.

## [0.1.0-rc.28] - 2026-12-20

Additive minor release on schema major 1: adds the six optional
collection-coverage fields from `RepositoryAlert` verbatim to
`CodeScanningAlert` and `SecretScanningAlert` (eshu-hq/eshu-sdk#136,
Refs eshu-hq/eshu#12785). Adopting stamped secret scanning alerts requires
a lockstep `collector` pin at `collector/v0.2.0-rc.5` or later so host
admission admits the six new closed-world root keys.

### Added

- `securityalert/v1` adds six optional collection-coverage fields verbatim
  from `RepositoryAlert` to both `CodeScanningAlert` and
  `SecretScanningAlert`: `source_freshness`, `collection_coverage_state`,
  `collection_truncated`, `collection_pages_fetched`,
  `collection_state_filter`, and `collection_incomplete_reasons`
  (eshu-hq/eshu-sdk#136). Both structs remain flat metadata-only payloads
  and `DecodeSecurityAlertSecretScanningAlert` keeps its closed-world key
  rejection for all undeclared keys.

## [0.1.0-rc.27] - 2026-12-15

Additive minor release on schema major 1: adds a new fact kind without altering
any existing payload schema, so payloads from older producers decode unchanged.
No added key name matches the collector's sensitive-key heuristic, so no
`collector` release or allowlist change is needed to admit them.

### Added

- `aws/v1` adds `aws_cloudtrail_activity_summary` (`CloudTrailActivitySummary`,
  `CloudTrailActivityEvent`, `FactKindAWSCloudTrailActivitySummary`,
  `DecodeAWSCloudTrailActivitySummary`, `EncodeAWSCloudTrailActivitySummary`) at
  schema `1.0.0` (Part of eshu-hq/eshu#12858): a bounded, finding-anchored
  summary of redacted AWS CloudTrail `LookupEvents` tuples. Raw
  `CloudTrailEvent`, `requestParameters`, `responseElements`,
  `additionalEventData`, and `errorMessage` are excluded by construction and
  enforced by a reflective guard test. Decode strictly validates required
  non-blank strings, the closed `anchor_kind` enum (`access_key_id`,
  `principal_arn`), RFC3339 timestamps (`window_end >= window_start` and
  `window_end - window_start <= 24h`), ARN-shaped `resource_arns` (`arn:`
  prefix), and hard caps (at most 50 events, `user_agent` <= 256 runes,
  `resource_arns` <= 10 per event). Retention is active generation only, with no history.
  Includes canonical and `fixturepack` JSON Schemas and valid/invalid fixtures.

## [0.1.0-rc.26] - 2026-12-15

Additive minor release on schema major 1: every change is an optional field, so
payloads from older producers decode unchanged. No added key name matches the
collector's sensitive-key heuristic, so no `collector` release or allowlist
change is needed to admit them.

### Added

- `securityfinding/v1` `cloud_security_finding` gains additive optional fields
  (eshu-hq/eshu-sdk#133), a minor bump on schema major 1: `actor_summary`
  `principal_id`, `role_session_name`, and `user_name`, plus the top-level
  `is_sample` flag for provider-generated synthetic findings (for example
  GuardDuty `CreateSampleFindings`). Absent keys decode to `nil` and are not
  re-encoded, so payloads from older producers decode unchanged. No added key
  name matches the collector's sensitive-key heuristic, so no `collector`
  release or allowlist change is needed. Canonical and `fixturepack` JSON
  Schemas and the valid fixture are updated.

## [0.1.0-rc.25] - 2026-12-14

Additive minor release on schema major 1: every change is an optional field or
a new kind, so payloads from older producers decode unchanged. No added key
name matches the collector's sensitive-key heuristic, so no `collector`
release or allowlist change is needed to admit them.

### Added

- `secretsiam/v1` adds `vault_identity_group` (`VaultIdentityGroup`,
  `FactKindVaultIdentityGroup`, `DecodeVaultIdentityGroup`,
  `EncodeVaultIdentityGroup`) at schema `1.0.0`. `group_join_key` is required;
  group ID, name, type, namespace, cluster, policy names and join keys, member
  entity and group IDs, and external alias fields are optional. Includes
  canonical and `fixturepack` JSON Schemas and valid/invalid fixtures. The
  core wire constant and fact-kind registry entry land with its producer
  (eshu-hq/eshu-sdk#111).
- Optional plaintext structural fields next to the existing fingerprints
  (eshu-hq/eshu-sdk#111): `gcp_dns_record` (`record_name`, `targets`);
  `gcp_iam_policy_observation` (`member_principals`, non-personal principals
  only); `gcp_image_reference` (`source_kind`, `workload_name`);
  `vault_auth_mount` (`mount_path`, `namespace`, `accessor`, `description`);
  `vault_auth_role` (`mount_path`, `role_name`, `auth_method`, `namespace`,
  `vault_cluster_id`, `policy_names`, `bound_service_accounts`,
  `bound_namespaces`, `bound_aws_arns`, `bound_gcp_service_accounts`,
  `bound_audiences`, `bound_claims_keys`, `alias_name_source`);
  `vault_acl_policy` (`policy_name`, `namespace`, `vault_cluster_id`,
  `rule_count`) and its rules (`path`, `denied_parameters_present`,
  `allowed_parameters_keys`); `vault_secret_engine_mount` (`mount_path`,
  `engine_type`, `engine_version`, `namespace`, `accessor`, `description`,
  `configured_roles`); `vault_kv_metadata` (`mount_path`, `kv_path`,
  `namespace`, `vault_cluster_id`, `current_version`, `max_versions`,
  `cas_required`, `custom_metadata_keys`); `vault_identity_entity`
  (`entity_id`, `entity_name`, `namespace`, `policy_names`, `group_ids`);
  `vault_identity_alias` (`alias_name`, `mount_accessor`, `mount_path`,
  `namespace`); `work_item.record` (`priority`, `resolution`, `labels`,
  `components`, `fix_versions`, `parent_key`, `epic_key`, `sprint_name`,
  `sprint_state`, `subtask_keys`, `issue_links` of `WorkItemIssueLink`);
  `work_item.external_link` (`commit_sha`, `branch_name`,
  `pull_request_url`, `sanitized_url`, `repository_url`, `link_source`);
  `documentation_document` (`document_class`, `ancestors`, `space_key`,
  `version_author_id`); `documentation_section` (`heading_level`);
  `documentation_link` (`macro_type`, `anchor_text`).

### Changed

- `work_item.record` `summary`, `project_name`, and `source_url`, and
  `work_item.external_link` `title` and `url`, may now carry plaintext values;
  URLs must be sanitized (query string, fragment, and userinfo stripped).
  Collectors that emit the redacted empty string decode unchanged. No
  work-item struct declares an email field.
- `CHANGELOG.md` entries `[0.1.0-rc.17]` and `[0.1.0-rc.16]` move to
  `CHANGELOG-archive-2.md` to stay under the file cap.

### Security

- No Vault struct declares a secret value, secret ID, AppRole role ID, token,
  lease, or other credential field; key-name fields carry names only.
  `TestVaultStructsDeclareNoSecretValueFields` locks the forbidden fragments,
  and the collector module's `TestPlaintextStructuralSchemaKeysAreShareSafe`
  checks every key of the changed schemas against `IsSensitiveKeyName`.

## [0.1.0-rc.24] - 2026-12-13

Adopting `security_alert.secret_scanning_alert` requires a lockstep
`github.com/eshu-hq/eshu-sdk/collector` pin. The kind is admission-first: a
host must run a `collector` version at or after the eshu-hq/eshu-sdk#110 merge
commit, which closes the kind's root-key set to the declared fields, before
any producer emits it. An older host admits undeclared root keys (for example
`excerpt`, `context`, or `token_count`) and commits them to fact storage before
this decoder rejects them as `input_invalid`. Pin this `factschema` candidate
and that `collector` commit together in every producer and host.

### Added

- `securityalert/v1` adds `security_alert.code_scanning_alert`
  (`CodeScanningAlert`, `FactKindSecurityAlertCodeScanningAlert`,
  `DecodeSecurityAlertCodeScanningAlert`,
  `EncodeSecurityAlertCodeScanningAlert`) and
  `security_alert.secret_scanning_alert` (`SecretScanningAlert`,
  `FactKindSecurityAlertSecretScanningAlert`,
  `DecodeSecurityAlertSecretScanningAlert`,
  `EncodeSecurityAlertSecretScanningAlert`, `KnownSecretValidities`,
  `KnownSecretResolutions`), both at schema `1.0.0`. Decode rejects a blank
  `repository_id`, `rule_id`, or `secret_type` as `input_invalid`. The secret
  scanning contract is metadata only: no field can carry a raw secret or
  snippet, `validity` and `resolution` are closed enums, and its decode rejects
  any undeclared payload key as `input_invalid` without echoing the value.
  Includes canonical and `fixturepack` JSON Schemas, fixtures, and
  redaction-canary tests (eshu-hq/eshu-sdk#110).
- `vulnerability/v1` adds `vulnerability.changed_name` (`ChangedName`,
  `FactKindVulnerabilityChangedName`, `DecodeVulnerabilityChangedName`,
  `EncodeVulnerabilityChangedName`) at schema `1.0.0`, byte-identical to core's
  in-tree schema, so the OSV delta poller's facts pass admission
  (eshu-hq/eshu-sdk#110).
- Optional, backward-compatible fields (eshu-hq/eshu-sdk#110):
  `oci_registry.image_manifest` (`annotations`, `subject`, `os`,
  `architecture`, `variant`, `created`, `licenses`, `vendor`,
  `base_image_name`, `base_image_digest`, `source_repository`,
  `source_revision`); `oci_registry.image_index` (the same provenance fields
  without the platform triple, plus `platform_manifests` of
  `PlatformManifest`); `oci_registry.image_descriptor` (`annotations`,
  `subject`, `os`, `architecture`, `variant`); `ci.run` (`workflow_id`,
  `workflow_path`, `triggering_actor`, `head_commit`, `pull_requests`,
  `referenced_workflows`); `ci.deployment_event` (`provider_repository_id`);
  `attestation.signature_verification` (`dsse_envelope_verified`,
  `verifier_identity`, `issuer`, `subject_alternative_name`,
  `rekor_log_index`, `rekor_log_id`, `rekor_integrated_time`,
  `transparency_log_verified`); `package_registry.package` (`licenses`,
  `maintainers`); `package_registry.package_version` (`licenses`,
  `attestations_present`). `ociregistryv1.ProvenanceAnnotationKeys` lists the
  standard OCI provenance annotation keys.
- `aws/v1` adds `aws_service_attempt` (`ServiceAttempt`,
  `FactKindAWSServiceAttempt`, `DecodeAWSServiceAttempt`,
  `EncodeAWSServiceAttempt`): one service collection attempt per account and
  region, with a closed `outcome` enum (`succeeded`, `degraded`, `failed`).
  Decode rejects an unknown `outcome`, or a blank `account_id`, `region`, or
  `service_kind`, as `input_invalid`. Includes canonical and `fixturepack` JSON
  Schemas and valid/invalid fixtures (Part of eshu-hq/eshu#12522).

## [0.1.0-rc.23] - 2026-12-12

### Added

- `kuberneteslive/v1` adds `kubernetes_live.platform_resource`
  (`PlatformResource`, `FactKindKubernetesLivePlatformResource`,
  `DecodeKubernetesLivePlatformResource`, `EncodeKubernetesLivePlatformResource`),
  with a closed `family` enum (`argocd`, `crossplane`, `karpenter`, `grafana`),
  typed per-family metadata summaries, canonical and `fixturepack` JSON Schemas,
  and valid/invalid fixtures (Part of eshu-hq/eshu#12639, eshu-hq/eshu#12643).
- `aws/v1` declares `service_kind` as a named, optional field
  (`Relationship.ServiceKind`, a `*string` with `omitempty` matching
  `Resource.ServiceKind`) of `aws_relationship` instead of an undeclared
  `Attributes` pass-through key (eshu-hq/eshu-sdk#125; additive minor v1
  change, non-breaking, no decode shim). The generated schema gains the
  `service_kind` property outside `required`: a payload with the key absent
  or null decodes with a nil `ServiceKind` (so a previously explicit JSON
  `null` is omitted on re-encode), a string value now lands on
  `Relationship.ServiceKind` rather than `Attributes["service_kind"]`, and
  a non-string `service_kind` value now dead-letters as `input_invalid`. On
  encode, `EncodeAWSRelationship` and `Relationship.MarshalJSON` keep
  non-empty plain string `Attributes["service_kind"]` callers byte-identical:
  a non-nil `ServiceKind` wins, when it is nil a non-empty plain `string`
  `Attributes["service_kind"]` is promoted to the top-level key, and empty,
  nil, or non-string `Attributes["service_kind"]` values are omitted.

### Changed

- Raise the minimum Go toolchain directive in `go.mod` from `1.26.11` to
  `1.26.12` to pick up standard library `net/http` fixes (`GO-2026-7049`).

## [0.1.0-rc.22] - 2026-12-10

### Added

- `securityfinding/v1` extends `CloudSecurityFinding` with additive-optional
  vulnerability and GuardDuty enrichment fields (`fix_available`,
  `exploit_available`, `epss_score` validated in `[0, 1]`, `cve_id`,
  `package_name`, `installed_version`, `fixed_version`, `remediation_action`,
  `archived_count` validated `>= 0`) and extends `AffectedResource` with
  optional container image fields (`platform`, `image_digest`, `image_tags`,
  `repository_name`), preserving full backward compatibility with legacy
  payloads (eshu-hq/eshu-sdk#123, eshu-hq/eshu#12453).
- `securityfinding/v1` adds three strict v1 fact contracts with
  `FactKind*` constants, `Decode*`/`Encode*` seams (direct-map encoding),
  canonical and `fixturepack` JSON Schemas, and valid/invalid fixtures
  (eshu-hq/eshu-sdk#123, eshu-hq/eshu#12453):
  - `cloud_resource_vulnerability_posture` (`CloudResourceVulnerabilityPosture`):
    per-resource vulnerability scan coverage (`scan_status` closed enum) and 12
    required non-negative severity/remediation counts.
  - `cloud_trusted_advisor_check` (`CloudTrustedAdvisorCheck`): check-level
    Trusted Advisor posture (`status` and `source` closed enums) and 4 required
    non-negative resource counts.
  - `cloud_trusted_advisor_resource` (`CloudTrustedAdvisorResource`): flagged
    resource evaluations (`status` closed enum, optional `source` closed enum,
    and sanitized flat `metadata` map).

## [0.1.0-rc.21] - 2026-12-09

### Added

- `observability/v1` and `incident/v1` add additive-optional plaintext
  structural fields on observed/source/record structs and seven new typed v1
  kinds (`observability.contact_point`, `observability.active_alert`,
  `observability.service_graph_edge`, `incident.alert`, and
  `incident_routing.observed_pagerduty_{escalation_policy,schedule,service_dependency}`),
  preserving legacy fingerprint compatibility and redaction by schema
  construction (eshu-hq/eshu-sdk#109).
- `securityfinding/v1` adds the provider-neutral `cloud_security_finding`
  v1 fact contract (eshu-hq/eshu-sdk#118, eshu-hq/eshu#12404):
  `CloudSecurityFinding`, `ActionSummary`, `ActorSummary`, and
  `AffectedResource`, `FactKindCloudSecurityFinding`,
  `DecodeCloudSecurityFinding` / `EncodeCloudSecurityFinding`, canonical and
  `fixturepack` schemas, and valid/invalid fixtures. `DecodeCloudSecurityFinding`
  strictly validates required non-empty strings, closed enums (`severity_label`,
  `record_state`, optional `category`, optional `workflow_status`), bounded
  `severity_score` (0..100), non-negative `event_count`, and RFC3339
  `first_seen_at`/`last_seen_at` timestamps while keeping the top-level JSON
  Schema open and nested action/actor summaries sanitized.

## [0.1.0-rc.20] - 2026-11-15 (unpublished)

This candidate source is not tagged. Publishing it needs the `release`
workflow dispatch against the merged commit, and no proxy verification is
claimed for it.

### Added

- `kuberneteslive/v1` gains thirteen typed fact kinds (eshu-hq/eshu-sdk#108,
  Wave 0 of eshu-hq/eshu#12233): `kubernetes_live.service`, `.ingress`,
  `.node`, `.persistent_volume_claim`, `.persistent_volume`,
  `.config_map_metadata`, `.secret_metadata`, `.network_policy`, `.hpa`,
  `.pdb`, `.external_secret`, `.gateway_route`, and `.gitops_application`,
  with `DecodeKubernetesLive*` / `EncodeKubernetesLive*` seams, canonical and
  `fixturepack` schemas, and valid/invalid fixtures. Each requires only
  `object_id`; `secret_metadata` also requires `observation_source`, a closed
  `inferred_ref` / `live_metadata` schema enum. The family stays
  metadata-only: no Secret or ConfigMap data values, certificates, condition
  messages, or unbounded annotation maps.
- `kubernetes_live.pod_template` (`PodTemplate`, `PodTemplateContainer`) gains
  optional `node_name`, `secret_refs`, `configmap_refs`, `pvc_refs`,
  `security_context`, `restart_count`, and `conditions`, plus per-container
  `cpu_request`, `cpu_limit`, `memory_request`, `memory_limit`,
  `security_context`, and `restart_count` (additive minor, no decode shim).
  Payloads without these keys decode unchanged, with the new fields nil.
  The `collector` redaction scanner still rejects keys containing `secret`
  (`secret_refs`, `tls_secret_names`, `target_secret_name`, `secret_type`,
  `secret_key`), so the valid fixtures omit them until a scoped carve-out
  lands in `collector`.
- `sbom.document` (`sbom/v1.Document`) and `attestation.statement`
  (`sbom/v1.Statement`) gain optional `subject_kind` and `subject_id` fields
  for typed host/AMI subject identification (`"ami"`, `"host"`, `"ec2"`,
  `"ec2_instance"`, `"vm_host"`, `"container_image"`; eshu-hq/eshu#12310;
  additive minor, no decode shim). Both fields are omitted when nil so existing
  container-digest payloads stay wire-identical, and both canonical and
  `fixturepack` schemas declare them as nullable strings outside `required`.
- `cloudflare/v1` additive minor factschema family (eshu-hq/eshu#12301, part of
  eshu-hq/eshu#12316): eight typed payload contracts (`cloudflare_zone`,
  `cloudflare_dns_record`, `cloudflare_waf_ruleset`, `cloudflare_edge_rule`,
  `cloudflare_zero_trust_tunnel`, `cloudflare_access_app`,
  `cloudflare_logpush_job`, `cloudflare_collection_warning`), `DecodeCloudflare*`
  / `EncodeCloudflare*` seams, direct `map[string]int32` coercion in the map
  decoder (`anyToInt32Map`), canonical + `fixturepack` JSON Schemas, and 16
  valid/invalid fixture payloads with zero secret, credential, raw-expression,
  or raw-log-body fields. No schema-version or stable-key change for existing
  kinds.
- `aws/v1` gains 17 additive attack-surface `ResourceType*` constants (using
  the existing prefix-free convention: `ResourceTypeAutoScalingGroup` through
  `ResourceTypeRoute53HostedZone`, including `ResourceTypeVPCRouteTable` =
  `aws_vpc_route_table`), canonical `WarningKind*` and `ErrorClass*` constants
  for `aws_warning`, and 10 typed nested-attribute shapes + `Decode*` accessors
  staged contract-first for Epic `eshu-hq/eshu#12317` (ahead of `#12304` live
  collector loaders and `#12305` core reducers; no core reducer reads them yet),
  aligned with live/core AWS scanner keys (`type`/`security_groups` on ELBv2
  load balancers, `subnet_ids` on ASG, `advanced_security_enabled`/
  `node_to_node_encryption_on` on OpenSearch, `logging_enabled` on CloudTrail)
  and sharing `factschema/internal/jsonnum` for exact `json.Number` integer
  decoding. All existing v1 JSON schemas remain unchanged.
- `terraformstate/v1` expands `DriftAllowlistFor` with explicit non-secret leaf
  dot-paths (never whole composite blocks or `tags`) for `aws_autoscaling_group`,
  `aws_launch_template`, `aws_lb`, `aws_lb_target_group`, `aws_lb_listener_rule`,
  `aws_wafv2_web_acl`, `aws_opensearch_domain`, and `data.aws_lb_target_group`,
  omitting secret-bearing fields/sub-blocks (`user_data`, `master_user_options`,
  `authenticate_oidc`, `saml_options`, `jwt_options`; eshu-hq/eshu#12317,
  #12307).
- `vulnerability.affected_product` gains optional version-range fields (`version_start_including`, `version_start_excluding`, `version_end_including`, `version_end_excluding`, eshu-hq/eshu#11098).
- `fixturepack/payloads/source_terms_golden.json` gains a `vulncheck_nvdpp` row
  (eshu-hq/eshu#10720, collector#103): license
  `LicenseRef-VulnCheck-NVDPP-Terms` and a one-line attribution. The attribution
  wording is Eshu's proposal, not legal advice, and no vendor confirmed it. No
  payload schema, stable key, or wire change; the collector source ships off.
  The golden's SHA-256 is now
  `8f1107d2525569d5046f7bb0618d992e003fe3e2ef1e6a505f509fa5100e06ca`.
- `vulnerability.cve` declares six optional fields the vulnerability collector
  already emits, `collector_instance_id`, `source_identifier`, `descriptions`,
  `cwes`, `cvss_metrics`, and `correlation_anchors` (eshu-hq/eshu#10755, part of
  eshu-hq/eshu#9209; additive minor, no decode shim). Nothing is narrowed and no
  field becomes required: `advisory_id` is still the only required key, and the
  wire `schema_version` stays `1.0.0` because every older and current fact still
  decodes unchanged. Declared types follow what the NVD, CVE List, GHSA, OSV,
  and GitLab Gemnasium envelopes write: `collector_instance_id` and
  `source_identifier` are strings, `descriptions` is a list of `{lang, value}`
  objects, `cvss_metrics` is an open object (NVD maps a version key to a list of
  metric objects; the CVE List maps a container and version key to one metric
  object), `correlation_anchors` is a list of strings, and `cwes` is a list
  whose elements are id strings (NVD, GitLab Gemnasium) or `{"cwe_id": ...}`
  objects (CVE List). The `cwes` schema therefore declares element
  `type: ["string", "object"]` rather than open `items: true`, which the
  collector conformance validator cannot compile; `internal/schemagen` applies
  that in a post-step. The reducer still does not attach CWEs; the advisory
  query reads `cwes` at read time. The generated schema only gains optional
  properties, mirrored into the fixture-pack copy in lockstep.
- The fixture pack gains `payloads/nvd_verdict_keys_golden.json` and
  `NVDVerdictKeysGolden()` (eshu-hq/eshu-sdk#93, part of eshu-hq/eshu#9209,
  refs eshu-hq/eshu#10732): the shared vector for the NVD window and baseline
  checkpoint verdict keys a satellite stamps on `vulnerability.source_snapshot`
  and the core extension host reads. Each section lists the payload keys with
  their JSON type, unit and reader, then named cases: a stamped payload, its
  scope id, the commit outcome the core reader reaches (`advanced`, `held`,
  `not_covered` with a closed reason, `refused` with a closed class), and an
  `emitted_by_collector` flag that is false for reader pins the collector never
  emits. eshu-hq/eshu-sdk#97 extends the baseline section with the resume
  position: keys `nvd_baseline_advance_to_cve_id` (conditional) and
  `nvd_baseline_year_generated_unix_us` (always, so core can refuse a seed
  rollback), four-segment scopes, and a `position` block (scope grammar,
  round-trip and rejection cases, byte-order cases). The four older emitted
  baseline cases gain the year stamp; the other 23 are unchanged. No collector
  stamps these keys and core does not read them yet. This adds the vector and
  its shape tests only, and no payload schema, decoder, stable key, or wire
  change. SHA-256 of the file: `fdb456f8bac262f62374514e041663d8a771e3f5993c9a63fc759815c9b670f9`.
  The key set tracks core `f6c9b68d4d5d` (replayed at `6bf9450d7acb`), the
  collector window builder `ffbeade7d383`, and the collector's unmerged
  `drive/158-nvd-baseline-snapshot-keys` at `6965a17` for the baseline keys.

## Older entries

Entries `0.1.0-rc.19` through `0.1.0-rc.16` are in
[CHANGELOG-archive-2.md](CHANGELOG-archive-2.md). Entries from `0.1.0-rc.15`
back to `0.1.0` are in [CHANGELOG-archive.md](CHANGELOG-archive.md).
