# Storage & Security Requirements Checklist: s3 block

**Purpose**: Unit tests for the requirements — presigned URL handling, key derivation, content-type/size enforcement,
credentials, logging, failure recovery, and generator scope (only what was selected, golden, gate coverage).
**Created**: 2026-12-06
**Audience / depth**: PR reviewer, standard (focus given in the `/speckit-checklist` arguments).
**Feature**: [spec.md](../spec.md)

## Presigned URL handling

- [x] CHK001 Are upload and download URL lifetimes quantified with defaults? [Clarity, Spec §FR-014] — 5m / 1m, env-configurable.
- [x] CHK002 Are bounds defined for configured lifetimes (non-positive, above the presigning maximum)? [Edge Case, Spec §FR-014] — added during this run: ≤0 or >7 days falls back to the default.
- [x] CHK003 Is it specified that the content type is bound into the upload signature, so another type is refused? [Completeness, Spec §FR-006, US3-2]
- [x] CHK004 Are tampered and expired URL outcomes specified? [Coverage, Spec §US3-3] — storage refuses with 403, nothing stored.
- [x] CHK005 Is the response shape of the upload ticket fully specified (id, url, method, headers, expiry)? [Completeness, Spec §FR-009, contracts/generated-http.md]
- [x] CHK006 Is the download's content disposition defined, including non-ASCII names? [Clarity, Spec §FR-011, Edge Cases] — ASCII fallback + RFC 5987 `filename*`.
- [x] CHK007 Is the transport security of presigned URLs and the bucket's visibility stated? [Gap→resolved, Spec §Assumptions] — added: private bucket, HTTPS on real S3, local mock is HTTP.

## Key derivation & authorization

- [x] CHK008 Is it explicit that no storage key contains client input other than validated UUIDs? [Completeness, Spec §FR-007, FR-013]
- [x] CHK009 Is the upload id's generation (randomness) specified? [Clarity, Spec §FR-007] — added: random v4 UUID.
- [x] CHK010 Is an upload bound to its item so it cannot be confirmed on another item? [Coverage, Spec §Edge Cases] — staging key contains the item id.
- [x] CHK011 Are scopes defined for each new route and consistent with the existing item routes? [Consistency, Spec §FR-009–FR-011] — write/write/read.
- [x] CHK012 Are id and upload-id formats validated before any storage call? [Completeness, Spec §FR-013, US3-7]

## Content-type & size enforcement

- [x] CHK013 Is the allowed content-type list defined with a default and a matching rule? [Clarity, Spec §FR-009, FR-014] — added: exact, case-sensitive, parameters only if listed.
- [x] CHK014 Is content type re-checked at confirm against what storage holds, not what the client claimed? [Consistency, Spec §FR-010, Edge Cases]
- [x] CHK015 Is the size limit quantified and its enforcement point stated (presigned PUT cannot cap size)? [Clarity, Spec §FR-010, Assumptions] — 10 MiB, enforced at confirm.
- [x] CHK016 Is the boundary behaviour of size defined (equal to max, zero bytes)? [Edge Case, Spec §Edge Cases, data-model `AllowsSize`] — `size <= max` allowed; 0 bytes accepted (added).
- [x] CHK017 Is it specified what happens to a rejected staged object? [Completeness, Spec §FR-010, US3-5] — deleted before the error returns.
- [x] CHK018 Are file-name rules defined, including injection-relevant characters for the header? [Completeness, Spec §FR-013] — no `/`, `\`, `"`, control characters; 1–255.

## Failure handling & recovery

- [x] CHK019 Are storage failure codes defined per operation and per route? [Clarity, Spec §FR-006, US3-8, research R6]
- [x] CHK020 Is the confirm sequence ordered so every partial failure is recoverable, and is each failure's outcome specified? [Gap→resolved, Spec §FR-010] — added: copy → save → publish → delete staged; post-save cleanup failure logged, not returned; scenario `@attachments_confirm_cleanup_failure`.
- [x] CHK021 Is the delete-item order and its partial-failure outcome specified? [Coverage, Spec §FR-012, US4-2, Edge Cases] — object first; item-delete failure afterwards documented and retry-safe.
- [x] CHK022 Is the behaviour for abandoned uploads defined? [Edge Case, Spec §Edge Cases] — lifecycle rule on `uploads/` (1 day) documented in the storage skill.
- [x] CHK023 Are concurrency expectations for confirm vs. update stated? [Coverage, Spec §Clarifications] — last write wins, same as update, no lock.
- [x] CHK024 Are rollback requirements defined for the schema change? [Completeness, data-model §SQL schema] — `000002` down migration drops the four columns.

## Credentials, secrets & logging

- [x] CHK025 Is it specified that no real credential reaches generated files? [Completeness, Spec §FR-016, Constitution VI] — only dummy `local` keys for a mock that ignores signatures.
- [x] CHK026 Is the source of production credentials stated? [Assumption, Spec §Assumptions] — AWS SDK default chain.
- [x] CHK027 Are logging prohibitions precise enough to check (what may and may not be logged, where)? [Clarity, Spec §FR-024, plan Integration·In] — URLs/bodies never; controller Finished fields pinned; regex scenario `@s3_no_url_logging`.
- [x] CHK028 Is rate limiting addressed? [Gap→resolved, Spec §Assumptions] — explicitly out of scope, consistent with all generated routes.

## Generator scope

- [x] CHK029 Is "only what was selected" specified for code, config, compose, skills and docs? [Completeness, Spec §FR-022, plan Constitution V] — `blocks/s3/` or `has "s3"`; sqs-only output byte-identical (loggerAdapter guard, plan Packages note).
- [x] CHK030 Is the golden expectation measurable? [Measurability, Spec §SC-005, FR-022] — golden checksums unchanged.
- [x] CHK031 Is gate coverage enumerated across servers, auth, databases, events, worker and otel? [Coverage, Spec §SC-001, research R13] — 1 `@gate` + 5 `@gate_full` rows.
- [x] CHK032 Are shared settings between sqs and s3 free of conflicts (region, endpoints, ports)? [Consistency, Spec §Edge Cases, FR-014, research R10] — shared `AWS_REGION`, separate endpoints, ports 9100/9101 avoid 9000/9324.
- [x] CHK033 Are vendor-term allowances specified for every new product name? [Consistency, Spec §FR-023, T006] — S3/AWS terms, Lyrebird, otelaws.
- [x] CHK034 Is the single construction point and its test hook specified, including the endpoint rule for real AWS? [Completeness, Spec §FR-002, US5] — `BaseEndpoint` only when non-empty (also agreed with INIT-027).
- [x] CHK035 Is the local emulator's limitation (stateless) stated so nobody mistakes it for storage? [Clarity, Spec §Clarifications, FR-016] — README note required.
- [x] CHK036 Is the BDD fake's contract (signature, content type, expiry, failure modes) specified well enough to write the steps? [Completeness, Spec §FR-017, FR-018, contracts/generated-s3-block.md]

## Notes

- Seven items failed on first pass (CHK002, CHK007, CHK009, CHK013, CHK016, CHK020, CHK028); the spec, data-model,
  plan, research, contracts and tasks were updated in this run and every item now passes.
