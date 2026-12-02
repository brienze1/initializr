# Messaging & Worker Requirements Quality Checklist: INIT-012

**Purpose**: Unit tests for the requirements of the messaging ports, rabbitmq block and worker entrypoint (reviewer
depth: standard, PR gate)
**Created**: 2026-12-02
**Feature**: [spec.md](../spec.md)

## Delivery contract

- [x] CHK001 Are all four handler outcomes (nil, error, non-retryable, exhausted) mapped to an explicit broker effect? [Completeness, Spec §FR-012] — FR-012 + contract table in `contracts/generated-messaging.md`
- [x] CHK002 Is "retries exhausted" quantified (deliveries vs retries)? [Clarity, Spec §US2-5] — "1 delivery + 3 retries", default `MAX_RETRIES=3`
- [x] CHK003 Are undecodable payloads, failed validation and unsupported types classified? [Coverage, Spec §FR-012, Clarifications] — all non-retryable
- [x] CHK004 Is panic behaviour in a consumer controller specified? [Edge Case, Spec §Edge Cases] — treated as retry
- [x] CHK005 Is the classification of service errors (4xx vs 5xx) specified for the example consumer? [Clarity, contracts/generated-messaging.md] — 4xx `BaseError` → non-retryable, else retry
- [x] CHK006 Are retry delay and retry-count transport defined? [Completeness, Spec §FR-020, research R5] — `RETRY_DELAY` TTL queue + `x-retry-count`
- [x] CHK007 Is the fake's deviation from real timing documented? [Consistency, Spec §FR-024] — fake redelivers without waiting `RETRY_DELAY`
- [x] CHK008 Are delivery guarantees and ordering stated? [Assumption, Spec §Assumptions, Clarifications] — at-least-once, broker ordering only, consumers idempotent

## Publishing

- [x] CHK009 Is the meaning of a successful `Publish` defined? [Clarity, Clarifications] — returns after the broker confirm
- [x] CHK010 Are batch semantics (chunking, partial failure) specified per broker? [Completeness, Clarifications] — SQS chunks of 10, any failed entry fails; RabbitMQ waits for all confirms
- [x] CHK011 Is partial fan-out failure across two brokers specified? [Exception Flow, Spec §Edge Cases] — PUB-01500, no retraction
- [x] CHK012 Is publishing while disconnected specified? [Exception Flow, Spec §Edge Cases] — fails immediately, no buffer
- [x] CHK013 Is the SQS message shape after the move to the port pinned so existing consumers are unaffected? [Consistency, Spec §FR-030, SC-006] — body = payload JSON, type/attributes as message attributes

## Broker failure and reconnect

- [x] CHK014 Are reconnect timing and duration quantified? [Clarity, Clarifications] — backoff 1s doubling to 30s, until stop
- [x] CHK015 Is readiness during reconnect specified per mode? [Coverage, Spec §FR-042, Clarifications] — 503 in worker/all, consumers not reported in api
- [x] CHK016 Is the reconnect path demonstrable without a live broker? [Measurability, Spec §Edge Cases, tasks T029/T036] — fake simulates a lost connection

## Run modes and readiness

- [x] CHK017 Are the three modes defined with what each starts and serves? [Completeness, Spec §FR-041] — table in contract
- [x] CHK018 Is the invalid-mode behaviour and message specified? [Exception Flow, Spec §US3-4, data-model] — exact text in data-model
- [x] CHK019 Is the `/health` shape fully specified, including empty maps and the effect of jobs on status? [Clarity, Spec §FR-042, data-model] — shape, `{}` cases, jobs never affect status
- [x] CHK020 Is it specified how non-default modes are tested in-process? [Measurability, Clarifications, research R9] — one test process per mode
- [x] CHK021 Is shutdown ordering for consumers and jobs relative to clients specified? [Completeness, Spec §FR-044, contract] — server → jobs → consumers → clients via lifecycle

## Scheduled jobs and locking

- [x] CHK022 Are schedule, TTL and lock-error policy defaults specified? [Completeness, Spec §FR-043] — `*/5 * * * *`, `4m`, `fail-open`
- [x] CHK023 Is the lock key and lock lifetime specified? [Clarity, Spec §FR-043, research R8] — `jobs:lock:<job>`, expires by TTL, never released early
- [x] CHK024 Are outcomes for held lock, lock error (both policies) and no-redis defined? [Coverage, Spec §US4] — skipped / run or skipped / no lock
- [x] CHK025 Is self-overlap within one process specified? [Edge Case, Spec §FR-043] — never concurrent with itself
- [x] CHK026 Is an invalid cron expression's behaviour specified? [Exception Flow, Spec §US4-5, tasks T041] — startup error naming job and expression

## Generator selection, validation and lockfiles

- [x] CHK027 Is entrypoint normalization (case, spaces, duplicates, empty, order) fully specified? [Clarity, Spec §FR-002, Edge Cases]
- [x] CHK028 Are error messages for every invalid entrypoint input specified? [Completeness, contracts/cli-entrypoints.md]
- [x] CHK029 Are CLI, MCP and JSON result consistent on the wire format? [Consistency, Spec §FR-002, Clarifications] — one string everywhere
- [x] CHK030 Is catalog ordering defined so existing consumers of indexes are unaffected? [Consistency, contracts/cli-entrypoints.md] — indexes 0–5 kept
- [x] CHK031 Are lock-atom keys for combined entrypoints defined? [Clarity, Spec §FR-005, data-model]
- [x] CHK032 Is the shared-overlay rule for blocks with common code specified? [Completeness, Spec §FR-006, research R3]

## Replaceability seams

- [x] CHK033 Is the single construction point of the broker connection specified, with its closer? [Completeness, Spec §FR-022]
- [x] CHK034 Are the port getters and which have test setters enumerated? [Clarity, contract Getters table] — and why SQS has none (research R11)
- [x] CHK035 Is the library boundary (where the broker library may be imported) stated measurably? [Measurability, Spec §US6-1, contract] — only `pkg/rabbitmq/**`
- [x] CHK036 Is "replacing the broker touches only infra" measurable? [Measurability, Spec §SC-003] — path set `internal/infra/dependency/**`

## Hooks

- [x] CHK037 Are the three hooks' signatures, defaults and application points specified? [Completeness, Spec §FR-013, contract]
- [x] CHK038 Is precedence between hook attributes and message attributes defined? [Ambiguity, contract §Publisher port] — message wins on a key clash

## Neutral naming and default-output stability

- [x] CHK039 Is neutrality defined with a verifiable scope? [Measurability, Spec §FR-046, tasks T049] — no names beyond imported open-source modules
- [x] CHK040 Is default-output stability tied to an existing automated check? [Measurability, Spec §FR-007, SC-002] — golden scenario, no regeneration
- [x] CHK041 Are local-development defaults distinguished from secrets? [Assumption, Spec §Assumptions, constitution VI]

## Dependencies and scope

- [x] CHK042 Is the dependency on INIT-013's API documented with the exact signatures? [Dependency, Spec §Assumptions]
- [x] CHK043 Are excluded items (Pub/Sub, standalone worker, other entrypoints) listed? [Scope, Spec §Clarifications, Assumptions]
- [x] CHK044 Is generated-repo coverage impact of untestable broker code addressed? [Non-Functional, research R10] — mechanics in `pkg/` (outside coverpkg), gate proves threshold
