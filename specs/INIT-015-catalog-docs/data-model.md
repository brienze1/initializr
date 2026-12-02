# Data Model: INIT-015

## Import allowlist (generated repo, `import-allowlist.txt`)

| Field | Type | Rule |
|---|---|---|
| layer | `domain` \| `application` \| `integration` | any other value is reported as an invalid line |
| module prefix | string | an import matches when it equals the prefix or starts with `prefix/` |

Comments (`#…`) and blank lines ignored. Rendered per selection (research R3).

## Boundary rule (check-imports)

| Importing package | May import |
|---|---|
| `internal/domain/**` | stdlib, `<module>/internal/domain/**`, `<module>/pkg/**`, allowlisted `domain` modules |
| `internal/application/**` | stdlib, `<module>/internal/{domain,application}/**`, `<module>/pkg/**`, allowlisted `application` modules |
| `internal/integration/**` | stdlib, `<module>/internal/{domain,application,integration}/**`, `<module>/internal/infra/properties`, `<module>/pkg/**`, allowlisted `integration` modules |
| `internal/infra/**`, `cmd/**`, any other `internal/` path (none is generated) | anything |
| `pkg/<x>/**` | stdlib, `<module>/pkg/<x>/**`, any third-party module |

## Vendor-term fixture (initializr, `test/integration/testdata/vendor_terms.json`)

| Field | Type | Rule |
|---|---|---|
| terms[].term | string | matched whole-word, case-sensitive |
| terms[].allowedBy | []string | selection tokens: block id (`redis`), family (`sql`, `messaging`), option (`server=gin`, `auth=jwt`); the term is allowed when any token is in the selection |
| exemptions[].path | glob | relative to the generated root; `**` spans directories |
| exemptions[].terms | []string | `*` = every term |

## Client kind (documentation entity in `replacing-a-client.md`)

kind, present-when (selection), file, function, returned type, test hook, closer registered (yes/no).
