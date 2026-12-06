# Deploy-Security Checklist: Deploy artifacts for lambda

**Purpose**: Unit tests for the requirements on IAM, secrets, retention, public exposure, image minimality, vendor
neutrality and gate testability. Audience: PR reviewer. Depth: standard.
**Created**: 2026-12-06
**Feature**: [spec.md](../spec.md)

Every item was evaluated against the artifacts. Items that failed on the first pass were fixed in the spec, and the fix is noted.

## IAM least privilege

- [x] CHK001 - Is every IAM action the role may perform enumerated per selected block, with no open-ended action set? [Completeness, Spec §FR-012–FR-015, FR-017] — enumerated per block in FR-012–015; FR-017 forbids anything else.
- [x] CHK002 - Is every IAM statement's resource scope specified (table + index, bucket prefixes, the specific queue, own log group)? [Clarity, Spec §FR-012–FR-015, FR-017; contracts/cloudformation-template.md]
- [x] CHK003 - Are the IAM action sets traced to the operations each block's adapter actually calls, rather than assumed? [Traceability, research R8] — dynamodb/s3 sets confirmed by the INIT-025/INIT-026 sessions; sqs/worker from INIT-024's contract.
- [x] CHK004 - Is the one non-specific resource form (log group `:*`) explicitly justified? [Clarity, Spec §US2-7, contract "Always"]
- [x] CHK005 - Is SC-005 ("0 wildcard actions, every permission scoped to a resource the template creates") measurable from the template text? [Measurability, Spec §SC-005; tasks T002]
- [x] CHK006 - Are the public invoke permissions (`Principal: "*"`) limited to the Function URL path and justified? [Clarity, Spec §FR-009] — `InvokedViaFunctionUrl: true` closes direct Invoke.

## Secrets handling

- [x] CHK007 - Is every secret-bearing setting identified by name (passwords, internal API key, broker URL, origin secret)? [Completeness, Spec §FR-016, FR-010, Edge Cases]
- [x] CHK008 - Are default values for secret parameters specified without contradiction (none vs empty for the optional origin secret)? [Consistency, Spec §Edge Cases, FR-010] — the conflict found by analyze (I1) is fixed.
- [x] CHK009 - Is it specified that parameter files carry no secret values? [Completeness, Spec §FR-018, Edge Cases]
- [x] CHK010 - Is logging/echo of the origin secret and the received header value addressed? [Gap → fixed, Spec §FR-021a] — added in this pass.
- [x] CHK011 - Is the use of plaintext Lambda environment variables for secrets an explicit, owned decision rather than an oversight? [Assumption, Spec §Clarifications] — the owner chose "parameters only" for non-AWS blocks; secret managers are outside this feature.
- [x] CHK012 - Is principle VI (no credentials in output) mapped to concrete requirements and checks? [Traceability, Spec §FR-026; plan Constitution VI; tasks T002]

## Data retention and deletion protection

- [x] CHK013 - Are retention attributes specified for every data resource type and explicitly excluded for non-data resources? [Completeness, Spec §FR-019, SC-004]
- [x] CHK014 - Is deletion protection specified beyond `DeletionPolicy` (table-level protection, point-in-time recovery)? [Completeness, Spec §FR-012]
- [x] CHK015 - Is the recovery path (re-import of a retained resource into a recreated stack) specified step by step? [Coverage/Recovery, Spec §FR-020, US3-2]
- [x] CHK016 - Are physical names of retained resources parameterized so a recreated stack can adopt them? [Clarity, Spec §FR-012, FR-013, US3-2]
- [x] CHK017 - Is encryption at rest specified for every data store (table, bucket, queues)? [Completeness, Spec §FR-012–FR-014]

## Public exposure

- [x] CHK018 - Is the choice of an unauthenticated Function URL (`AuthType: NONE`) and its compensating controls documented? [Clarity, Spec §FR-009, US4, FR-021] — app-level auth (jwt/internal key) plus the optional origin check.
- [x] CHK019 - Are the origin-secret behaviours defined for all states (unset, missing header, wrong value, correct value)? [Coverage, Spec §US4-1..4; contracts/origin-secret.md]
- [x] CHK020 - Is the rejection response specified precisely (status, error code, ordering relative to other middlewares)? [Clarity, Spec §US4-2, Clarifications] — `403`, `AUT-06403`, before CORS and routes.
- [x] CHK021 - Is the comparison method for the secret specified (constant-time)? [Clarity, Spec §FR-021]
- [x] CHK022 - Are all four S3 public-access-block flags, ownership enforcement and TLS-only access specified? [Completeness, Spec §FR-013]
- [x] CHK023 - Are exposure-related features deliberately excluded (CDN, custom domain, Function URL CORS, concurrency limits) listed? [Scope, Spec §Out of Scope] — concurrency and Function URL CORS were added in this pass.

## Image minimality

- [x] CHK024 - Is the exact content of the final image specified (files, user, entrypoint), with no shell or package manager? [Completeness, Spec §FR-005, FR-006, SC-003]
- [x] CHK025 - Is SC-003 measurable without running the image (final-stage text)? [Measurability, Spec §SC-003; tasks T002]
- [x] CHK026 - Are the accepted consequences of `FROM scratch` recorded (no shell, no RIE, CA bundle, tzdata)? [Assumption, Spec §Clarifications]
- [x] CHK027 - Is the build's architecture handling specified so it needs no emulation? [Clarity, Spec §Edge Cases; research R3]
- [x] CHK028 - Is the builder image version pinned and tied to the generated toolchain? [Consistency, Spec §FR-005; contracts/container-image.md]

## Vendor neutrality

- [x] CHK029 - Are account, region, domain and company values required to be parameters or pseudo-parameters? [Completeness, Spec §FR-010]
- [x] CHK030 - Is the vendor-neutrality check extended to the new files, with the allowed terms tied to the deploy option? [Coverage, Spec §FR-026; tasks T004]

## Testability via the gate

- [x] CHK031 - Are the gated selections enumerated exactly, including who adds the dynamodb/s3 row? [Clarity, Spec §FR-025, SC-001]
- [x] CHK032 - Is the lint strictness defined (errors and warnings both fail)? [Clarity, Spec §FR-023, SC-002]
- [x] CHK033 - Is the requirement that `make validate` stays container-free consistent with the gate's `docker build`? [Consistency, Spec §FR-008, Assumptions; plan Constitution I]
- [x] CHK034 - Are scope-guard requirements stated (no deploy files without the option, no resources for unselected blocks)? [Coverage, Spec §US1-1, US2-1, FR-003, FR-004]
- [x] CHK035 - Are failure paths of option selection specified with exact messages? [Coverage, Spec §US1-5, US1-6; contracts/cli-option.md]

## Dependencies & assumptions

- [x] CHK036 - Are cross-task contracts (INIT-024 binary/run mode/queue naming, INIT-025 table schema, INIT-026 bucket/operations) recorded with their source? [Dependency, Spec §Dependencies, Clarifications; research R4, R8, R9]
- [x] CHK037 - Is the endpoint-override behaviour on Lambda specified for every AWS client, consistently across the dependent tasks? [Consistency, Spec §FR-016b, FR-013]
- [x] CHK038 - Is the SQS queue-name constraint (no `.`) reconciled with the local default `items.commands`? [Conflict → resolved, Spec §FR-015]
