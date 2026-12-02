# INIT-010 — Route groups an external middleware can be attached to

Issue: #6 (part of #4) · Branch: `init-010`

## Decisions

- **D1 — Three groups in every API** (owner decision on #4: this is the second intended golden difference):
  - `public` — no authentication (`/health`).
  - `authenticated` — `/v1/...`. Each route declares a `dto.RouteRequirement{Scope, Tags}` and the router passes it to
    the group's authentication middleware, `adapter.AuthorizationValidator.Validate(requirement)`. The default
    implementation is today's JWT/JWKS validator, unchanged: it checks `Scope`. `Tags` (e.g. `step-up`) are metadata
    for stricter middlewares and the JWT validator ignores them. The example marks `DELETE /v1/items/{id}` with
    `step-up`.
  - `internal` — service-to-service, `/internal/v1/...`, guarded by a generic API-key header middleware. The header
    name and key come from properties (`INTERNAL_API_KEY_HEADER`, default `X-Api-Key`; `INTERNAL_API_KEY`, empty by
    default, which rejects every call). It uses a constant-time comparison and answers 401 `AUT-05401`. Example:
    `GET /internal/v1/items/{id}`.
- **D2 — `--auth jwt|none`** (an `api` block option, default `jwt`). `none` generates the same groups. The
  authenticated group's middleware comes from `GetAuthorizationValidator()`, which is the documented slot ("attach your
  authentication middleware here") and returns a pass-through. There is no JWK/JWT code, dependency, property, env var,
  mock, step or auth feature. Swapping the validator is a dependency-getter change, in both modes.
- **D3 — JWT pieces move to `options/auth/jwt/`** unchanged in behaviour (validator, JWK webservice, use case,
  getters, JWKS mock, token steps, `items_auth.feature`). `options/auth/none/` holds the pass-through and its getter.
  The shared HTTP client (`pkg/http`, its getter) is generated only when something uses it (`jwt` or
  `http-client`).
- **D4 — Golden.** The default output changes on purpose (groups, internal properties/env, requirement DTO, skill
  text), so the golden is regenerated in this PR.

## Requirements

- **FR-001** Every generated API (both servers, both auth modes) exposes the three groups; `/health` answers without
  credentials; `/v1/items` behaves as today; `GET /internal/v1/items/{id}` answers 200 with the right key and 401
  without or with a wrong key (BDD); an empty configured key rejects every call (middleware rule, documented in the
  skill — the in-process suite starts the app once, so it is not a scenario).
- **FR-002** `--auth none`: no `jwx` module, no JWK/JWT/JWKS file or env var, no token steps or auth feature; CRUD
  works without a token; the authorization getter carries the attachment-point doc comment.
- **FR-003** `catalog` lists `auth` (`jwt` default, `none`); unknown values fail with `invalid_input` on field `auth`.
- **FR-004** Route requirements reach the authentication middleware: the JWT validator still enforces scopes; tags
  are passed through.
- **FR-005** Skills (`rest-router.md`, both servers) document the three groups, requirements and the attachment
  point; generated README lists the internal route.

## Scenarios (initializr BDD)

- `features/generate/generate_auth.feature` (`@auth`): default = jwt files + `options.auth`; `none` = no JWT
  traces, slot comment, CRUD feature without token; unknown → exit 2 field `auth`; both modes have the internal
  group files and `INTERNAL_API_KEY`.
- `features/catalog/catalog.feature`: `api` has two options.
- `features/gate/generated_repo_gate.feature`: `--auth none` and `--auth none --server gin --with …` in `@gate_full`.
- Generated repo: `items_internal.feature` (200 / 401 missing / 401 wrong key).
- `template_integrity.feature`: atoms are now `api.auth-<a>.server-<s>[+<integration>]`.
- Golden regenerated.
