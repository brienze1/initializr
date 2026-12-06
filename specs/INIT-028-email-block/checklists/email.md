# Email Block Requirements Quality Checklist: INIT-028

**Purpose**: Unit-test the INIT-028 requirements (spec, plan, research, contracts, tasks) for security/privacy,
vendor neutrality and selection gating, provider parity, failure handling, the green gate and lockfile/renderer
correctness — before implementation.
**Created**: 2026-12-06
**Audience/depth**: PR reviewer, standard depth (focus given explicitly by `/spec-task`; no extra questions needed).
**Feature**: [spec.md](../spec.md)

## Security & Privacy

- [x] CHK001 - Is the set of values generated code may log for an email specified exhaustively (not "e.g.")? [Clarity, Spec §FR-012] — template name and recipient count only.
- [x] CHK002 - Do the requirements cover leakage through error text, not only through log calls? [Completeness, Spec §FR-012, research R11] — fixed during this run: `errs.InternalServerError` copies `err.Error()` into the response, so senders return the fixed `email send failed`.
- [x] CHK003 - Is it specified which configuration values are credentials and that they never reach generated files, fixtures or logs? [Completeness, Spec §Assumptions, research R8, constitution VI] — `SMTP_PASSWORD`, `RESEND_API_KEY`; `.env.example` empty values; BDD uses the fake literal `re_test_key`.
- [x] CHK004 - Is transport security for SMTP credentials defined? [Clarity, Spec §Assumptions] — STARTTLS when offered; PlainAuth only over TLS (standard library refuses it otherwise).
- [x] CHK005 - Are header-injection risks from user-controlled data (item name in Subject) addressed? [Edge Case, Spec §Edge Cases "Header injection"] — fixed during this run: RFC 2047 encoding; unit test asserts no injected header (T023).
- [x] CHK006 - Is HTML escaping of user data in the HTML body required and measurable? [Measurability, Spec §FR-006, §FR-015] — golden `item_created_escaped.html`.
- [x] CHK007 - Is the logging rule required to ship as guidance in generated repos, with exact wording traceable? [Traceability, Spec §FR-016, US4 AS2] — `email.md` contains "never log message bodies, codes or full addresses" (T051/T052).

## Vendor Neutrality & Selection Gating

- [x] CHK008 - Is it defined which files may name the vendor, in a way a test can enforce? [Measurability, Spec §US2 Independent Test, §FR-019] — term allowed only by `email-provider=resend` in `vendor_terms.json`.
- [x] CHK009 - Is "nothing for unselected blocks" stated for code, dependencies, config, tests, fakes, docs and skills of `email`? [Completeness, Spec §FR-016, §FR-017, §FR-020, constitution V] — plus `@email_absent` (T005).
- [x] CHK010 - Is the default output's byte-identity a requirement with a named check? [Measurability, Spec §FR-020, §SC-005] — `golden_output.feature`, no fixture change.
- [x] CHK011 - Are the option's validity rules (unknown value, option without block) specified with field and message? [Clarity, contracts/cli-email-option.md] — `use one of smtp, resend` / `not offered`.
- [x] CHK012 - Is the option's name collision risk with option-keyed overlay folders addressed? [Assumption, Spec §Clarifications, research R1] — named `email-provider`.

## Provider Parity (smtp vs resend)

- [x] CHK013 - Is it stated precisely what differs between the providers and what must be identical? [Consistency, Spec §SC-002, contracts/generated-email.md `+`/`S`/`R`] — feature/steps identical (0 differing lines).
- [x] CHK014 - Are message fields mapped for both providers, including reply-to and tags? [Completeness, research R4, data-model] — SMTP `Reply-To` + `X-Tag-<Name>`; Resend `ReplyTo`/`Tags`.
- [x] CHK015 - Are timeouts specified for both providers? [Completeness, Spec §FR-012a] — fixed during this run: context deadline or 10 s (SMTP), 10 s HTTP timeout (Resend).
- [x] CHK016 - Are required properties defined per provider, with defaults for optional ones? [Completeness, Spec §FR-007a, data-model Properties] — `SMTP_PORT` 587, `RESEND_BASE_URL` SDK default.
- [x] CHK017 - Is the SDK version pinned to a verified release? [Dependency, research R5] — `resend-go/v3` v3.17.0 verified from the module proxy.
- [x] CHK018 - Is the closer behaviour defined per provider? [Completeness, Spec §FR-009, T026/T046] — none for SMTP (one connection per send); idle connections for Resend.

## Failure Handling

- [x] CHK019 - Is the API's response to a send failure fully specified (status, code, persistence outcome)? [Clarity, Spec §FR-008] — 500, `EML-01500`, item stays.
- [x] CHK020 - Is the interaction with already-published events on email failure defined? [Edge Case, Spec §Edge Cases] — event stays published; no compensation.
- [x] CHK021 - Is the worker/consumer path's behaviour on email failure defined? [Coverage, Spec §Clarifications] — 5xx retryable via existing `classify`, verified in code.
- [x] CHK022 - Is invalid-message handling specified (which rules, where, which code)? [Completeness, Spec §FR-005, §Edge Cases] — rejected before the client, `EML-01500` in item creation.
- [x] CHK023 - Is missing configuration handled with a defined failure point and message? [Clarity, Spec §FR-007a] — start fails with `<NAME> is required` before listening.
- [x] CHK024 - Is retry/queueing explicitly excluded? [Scope, Spec §Assumptions] — no retry, queueing or outbox.

## Generated-Repo Green Gate

- [x] CHK025 - Are the exact gate combinations including `email` enumerated? [Measurability, Spec §FR-019, tasks T013/T041] — `@gate` 2 rows, `@gate_full` 8 rows covering gin, auth none, worker+rabbitmq, sqs, DBs, redis, http-client, otel, both providers.
- [x] CHK026 - Does "green" include the clean tree after `make validate` and an unchanged `go mod tidy`? [Completeness, Spec §US1 Independent Test, §SC-001] — the gate outline's steps.
- [x] CHK027 - Are tests required for the provider packages that coverage does not measure? [Coverage, Spec §FR-015] — `test/unit/pkg/{smtp,resend}_test.go`.
- [x] CHK028 - Do the testing requirements respect constitution IV (unit tests only for domain/`pkg/`)? [Consistency, Spec §FR-015] — template golden tests are BDD.
- [x] CHK029 - Is the otel interaction specified and gated? [Coverage, Spec §FR-007b] — `send email` span scenario + otel gate rows.

## Lockfiles & Renderer

- [x] CHK030 - Is the atom naming for an integration block's own option specified for both the script and the renderer? [Consistency, Spec §FR-018, contracts/lock-atoms.md, research R2].
- [x] CHK031 - Is it stated that existing atoms are unaffected by the renderer change? [Edge Case, research R2] — no integration owns a non-instance option today.
- [x] CHK032 - Are pair atoms with otel defined (and the email block's own `pairs` flag)? [Completeness, contracts/lock-atoms.md, Spec §Edge Cases] — `email` has no `pairs`; otel pairs cover it.
- [x] CHK033 - Is the CLI/MCP surface change (help row, catalog index) specified so existing assertions stay valid? [Consistency, contracts/cli-email-option.md, tasks T002/T003] — `email` at index 9, after otel.

## Ambiguities & Conflicts

- [x] CHK034 - Are all owner decisions recorded with the question and the answer? [Traceability, Spec §Clarifications] — provider shape, example, failure, otel span, required config.
- [x] CHK035 - Is any requirement left depending on an undecided external party? [Gap] — none; every decision is recorded in Spec §Clarifications.
