# Requirements Quality Checklist: generator correctness & generated-repo data integrity

**Purpose**: Unit tests for the INIT-025 requirements — selection/instance semantics, scope isolation, DynamoDB
persistence correctness, fake fidelity and BDD reachability, configuration/no-secrets, skills accuracy.
**Created**: 2026-12-06 · **Depth**: standard · **Audience**: PR reviewer
**Feature**: [spec.md](../spec.md) · [plan.md](../plan.md) · [research.md](../research.md)

Each item was run against the artifacts; the clause after the dash says what makes it pass.

## Requirement Completeness

- [x] CHK001 Is the items-owning instance defined for every selection shape (DynamoDB only, several DynamoDB,
  DynamoDB + SQL, SQL only, none)? [Completeness, Spec §FR-003] — FR-003, US4 #1–#4, data-model `ItemsStore`.
- [x] CHK002 Is what a secondary (non-items) instance receives fully enumerated for both kinds? [Completeness,
  Spec §FR-003] — contracts/cli-selection.md "Generated layout" rows per condition.
- [x] CHK003 Are key formats defined for every row type, including the name guard and the index keys?
  [Completeness, Spec §FR-007] — data-model.md item row and guard row tables.
- [x] CHK004 Is the condition of every write operation (create, same-name update, rename, delete) specified?
  [Completeness, Spec §FR-009–FR-011] — research R6.
- [x] CHK005 Are all fake operations, helpers and the expression grammar enumerated? [Completeness, Spec §FR-015] —
  contracts/fake-and-skills.md table + research R4.
- [x] CHK006 Are the configuration keys, env names and defaults defined per instance? [Completeness, Spec §FR-005]
  — data-model.md Properties.
- [x] CHK007 Is responsibility for creating the table (production and local) stated? [Completeness, Assumption] —
  Spec Assumptions (infrastructure-owned) + FR-006/research R9 (README commands for local).
- [x] CHK008 Are the shipped skill topics enumerated so their presence can be asserted? [Completeness, Spec §FR-018]
  — US5 #1, contracts skill outline, T002 `@dynamodb_skills` strings.
- [x] CHK009 Is the deploy-artifact contract another task depends on pinned, with its owner? [Dependency] —
  research R11 (INIT-027; whichever of INIT-025/027 merges second writes the stack section).

## Requirement Clarity

- [x] CHK010 Is "primary instance" defined unambiguously? [Clarity, Spec §FR-003] — "first instance in sorted
  selection order"; Clarifications note `dynamodb` sorts before `mysql`/`postgres`.
- [x] CHK011 Is the 404-vs-409 decision on a failed condition specified without guesswork? [Clarity, Spec §FR-010]
  — research R6: `ALL_OLD` returned row present → 409, absent → 404.
- [x] CHK012 Are error codes and descriptions fixed for every new outcome? [Clarity] —
  contracts/generated-api.md; Spec Clarifications (resolved from code) list the same codes.
- [x] CHK013 Is uniqueness comparison defined (case, normalisation)? [Clarity, Spec Edge Cases] — exact,
  case-sensitive (added in this checklist run).
- [x] CHK014 Is the TTL attribute's behaviour unambiguous? [Clarity, Spec §FR-008] — declared, `omitempty`, never set
  by items; skill explains lazy deletion.
- [x] CHK015 Is the endpoint override behaviour specified for empty and set values? [Clarity, Spec §FR-005] —
  empty by default, `BaseEndpoint` only when non-empty (research R9, T018).
- [x] CHK016 Is listing order specified? [Clarity, Spec §US1 #1] — unchanged contract: the list service sorts with
  `Items.NewestFirst()` (verified in `list_items.go.tmpl`), so store order does not matter.

## Requirement Consistency

- [x] CHK017 Do the error codes agree across spec, research, contracts and tasks? [Consistency] — first analyze
  pass fixed the `NF-01404` drift; all now `ITM-06/07/08404`, `ITM-12409`, `ITM-13409`, `IS-02500`.
- [x] CHK018 Is the properties type naming consistent with the SQL precedent and free of name clashes?
  [Consistency] — `DynamoDbConnection` type vs `dynamoDbConnection` constructor (analyze F1).
- [x] CHK019 Does the DynamoDB locking guidance agree with core persistence Rule 14? [Consistency, Spec §FR-018] —
  skill section 5 maps Rule 14 to conditional writes; US5 #3 requires no contradiction.
- [x] CHK020 Is "Primary" consistent between items ownership and SQL migrations naming? [Consistency] — plan:
  `Primary` = first of all instances, so a SQL instance behind a DynamoDB primary uses `migrations/<name>`; T002
  `@dynamodb_mixed_sql` asserts `migrations/catalog/` and `migrate-up-catalog`.
- [x] CHK021 Are the key-condition expressions written the same way everywhere? [Consistency] — `#pk = :pk AND
  begins_with(#sk, :prefix)` in research R5, T016, T002 (analyze F4).

## Acceptance Criteria Quality

- [x] CHK022 Is "default output unchanged" objectively measurable? [Measurability, Spec §SC-002] — golden
  checksums, existing `@golden` scenario, no regeneration allowed (T042).
- [x] CHK023 Is "only what was selected" measurable for DynamoDB? [Measurability, Spec §SC-003] — vendor fixture
  terms allowed only by `dynamodb`; `@dynamodb_scope_guard` regex `(?i)dynamo`.
- [x] CHK024 Is "no scans" measurable? [Measurability, Spec §SC-006] — `@dynamodb_layout` asserts no `Scan(` and an
  `IndexName` query.
- [x] CHK025 Is "green on arrival" tied to named combinations? [Measurability, Spec §SC-001] — six gate examples
  named in Clarifications and T005.

## Scenario & Edge Case Coverage

- [x] CHK026 Are lost-update scenarios defined for both update and delete? [Coverage, Spec §US2] — US2 #1, #2, #4.
- [x] CHK027 Are duplicate-name scenarios defined for create and rename, plus guard release? [Coverage, Spec §US3]
  — US3 #1–#5.
- [x] CHK028 Is the behaviour for items lacking a guard row (seeded/external data) defined? [Edge Case] — guard
  removal unconditional (Spec Edge Cases, research R6; added in this run).
- [x] CHK029 Is the concurrency window that delete protects stated? [Edge Case] — persistence read → write; event
  payload from the service's earlier read, as for every store (Spec Edge Cases; added in this run).
- [x] CHK030 Are store-failure outcomes specified for every items call and for health? [Exception Flow] — Edge
  Cases (500 `IS-02500`), health 503/`down` (contracts/generated-api.md).
- [x] CHK031 Are transaction cancellations for reasons other than conditions covered? [Exception Flow] — Edge
  Cases: any other reason → 500.
- [x] CHK032 Are interactions with redis, publishers, worker and otel specified? [Coverage, Spec §FR-013] — FR-013,
  Edge Cases, gate examples locking them (T042); otel clarification.
- [x] CHK033 Are invalid selection combinations (unnamed clash, duplicate name, bad name, db-schema on DynamoDB)
  covered with their exact existing errors? [Coverage, Spec Edge Cases] — contracts/cli-selection.md, T002
  `@dynamodb_errors` shaped like `@databases_invalid` (exit 2, stderr JSON).

## Fake Fidelity & BDD Reachability

- [x] CHK034 Is every client-interface method's caller identified so `deadcode -test` passes? [Spec §FR-016] —
  research R8 lists production vs step callers per method.
- [x] CHK035 Is the simulated competing writer's timing defined precisely enough to make the race deterministic?
  [Clarity, Spec §FR-015] — `BeforeNextWrite` fires once before the next `UpdateItem`/`TransactWriteItems`, after the
  persistence `GetItem`.
- [x] CHK036 Are fake semantics for transactions (all-or-nothing, per-action reasons, pre-state evaluation)
  specified? [Completeness] — contracts/fake-and-skills.md `TransactWriteItems` row.
- [x] CHK037 Are the generated steps independent of the item model so they compile when DynamoDB is a secondary
  instance? [Consistency] — attribute-map based steps (contracts; T025).
- [x] CHK038 Is the no-container/no-network constraint stated for the BDD suite and enforced by design? [Spec
  §SC-004] — fake installed through `Set<Title>DynamoDb`; compose service used only by `make compose-up`.

## Configuration, Secrets & Non-Functional

- [x] CHK039 Do requirements exclude credentials from config, docs, fixtures and tests? [Security, Constitution VI]
  — FR-005, research R9 (SDK default chain), plan Constitution Check VI.
- [x] CHK040 Are tracing requirements defined for the new client? [Non-Functional] — otel middleware in the getter
  (Clarifications; T018).
- [x] CHK041 Are performance targets intentionally out of scope? [Non-Functional] — plan Performance Goals: N/A
  beyond SC-006 (no scans); pagination out of scope (Assumptions).

## Skills Accuracy

- [x] CHK042 Is the mock skill required to match the fake's surface exactly? [Spec §FR-019] — FR-019; T039 writes it
  from T024's surface.
- [x] CHK043 Are vendor terms in shipped skill text constrained to the selection? [Spec §FR-021] — research R10 (no
  `SQS`/`LocalStack`/SQL product names in DynamoDB skills), T038.
- [x] CHK044 Is the skill routing in the generated `CLAUDE.md` specified? [Spec §FR-020] — T040 rows + `@dynamodb_skills`.
