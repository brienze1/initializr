# Feature Specification: Readable framework-free routes — group, verb, middlewares

**Feature Branch**: `init-023`

**Created**: 2026-12-05

**Status**: Draft

**Input**: GitHub issue #46 — "INIT-023 Readable framework-free routes: group + verb + middlewares, authorization as a
middleware" (follow-up to INIT-018 route contracts and INIT-017 native HTTP seam).

## Context

In every generated Go REST service (server `fiber` or `gin`), INIT-018 moved route declarations out of framework code
into one framework-free declaration per controller. It did that by turning each route into a record of separate
fields: method, group, path, authorization requirement, validation list and handler. To find out what runs for a
request, and in what order, a reader has to go into the server binding, which assembles the chain (native per-route
hook → authorization → validations → handler). The owner finds this much harder to read than the earlier style. In
the earlier style a route was written as a group, then a verb call carrying its path and, in run order, every
middleware, ending with the handler.

This feature keeps everything INIT-018 achieved: no framework in the declarations, identical declarations for both
servers, and one declaration per controller. It brings back the earlier reading order, and makes authorization one
more middleware written the same way as a payload or path validation.

The users of this feature are developers and AI agents working in a generated repository, who read existing routes
and add new ones, and the initializr maintainers, who keep every generated combination green.

## Clarifications

### Session 2026-12-05

- Resolved by the user (research step): route declarations use group + verb + middlewares, and authorization is a
  plain middleware argument `Validate(scope, tags...)`, never a separate requirement field or struct.
- Resolved from code: today's native per-route hook only fires for routes that declare a requirement
  (`if declared.Requirement != nil`), and every such route is authorized. Keying the hook on "the route has an
  authorization middleware" therefore keeps exactly today's behaviour.
- Resolved from code: a gin group's `"/"` registers `/v1/items/`, and `/v1/items` then answers `301`
  (`RedirectTrailingSlash`). Fiber's `Group("/items").Post("")` and gin's `group.POST("")` both register
  `/v1/items`, so `""` is the root path on both servers.
- Resolved from code: worker-only mode registers public routes, then installs a catch-all `RTE-01404` instead of the
  authenticated and internal groups. With `Register(groups)` registering all groups at once, the binding hands
  worker mode a router that registers nothing for those two groups, so the catch-all still answers them.
- Resolved from code: no generated block other than `api` (and the `server`/`auth` options) declares routes. The
  `worker`, `otel` and `rabbitmq` blocks only touch the router through `servesApi` and the `NativeHttp.Engine` hook,
  which keep their shape.

### Session 2026-12-05 (code review of the first implementation)

- Q: `groups.Authenticated` inside a route file does not say what the group is. Where are groups built? → A: In a
  framework-free integration router (`route/router.go`), like the old Fiber router: it registers health on the app,
  builds `/v1` and `/internal/v1` with their middlewares, and hands each controller declaration only the router it
  lives on (`item.Register(v1)`, `itemInternal.Register(internal)`). The `Groups` type is removed (user).
- Q: Is authentication per route or inherited? → A: Inherited. Authentication (token validation, claims put into the
  request context) is a `/v1` group middleware. A route only adds a scope check, `i.scope.Validate(scope, tags...)`,
  which reads the claims from the context (user).
- Q: How is the handler made mandatory? → A: A builder: `items.Post("").WithMiddlewares(...).Handle(i.create)`. A
  verb returns a route that is registered only when `Handle` receives the handler. Handlers are named methods (user).
- Q: Should the framework-native group handlers appear in the integration router? → A: No — the route file shows only
  what the app does. The framework binding attaches `NativeHttp.Authenticated` / `Internal` to the `/v1` and
  `/internal/v1` groups itself, right after the group's own middleware (trace, error handler, then authentication or
  the API key), so native group handlers run after authentication and can trust the identity (user, code review).
- Resolved from code: on fiber, group middleware also runs for unmatched paths, so an unknown `/v1/...` path without
  a token now answers `401` instead of `404`. No generated scenario covers that path. Gin, where group middleware
  only wraps matched routes, is unchanged.
- Resolved from code: worker-only mode is decided in infra. The binding hands the integration router an app whose
  sub-groups register nothing, so health is still served and everything else answers `RTE-01404`.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read a route top to bottom (Priority: P1)

A developer opens the item route declaration of a generated repository. Each route reads as: the group it belongs
to, the verb, the path, then the middlewares in the order they run (authorization with its scope and tags, path and
payload validations with their error codes), then the handler that calls the controller. The file receives the router it lives on (`v1`), never a
group catalogue. Nothing in that file
mentions a server framework, and the developer never has to open the server binding to know what runs.

**Why this priority**: it is the whole point of the issue. Readability of the route declarations is the problem
being solved.

**Independent Test**: generate a repository for each server and inspect the item declaration. It is written as
group + verb + middlewares, it has no field-style route records, it imports no framework, and it is byte-identical
between `fiber` and `gin`.

**Acceptance Scenarios**:

1. **Given** a generated repo (`fiber` or `gin`), **When** the item declaration is read, **Then** it receives the
   `v1` router, opens an `/items` sub-group, and registers each route as verb → `WithMiddlewares(scope, validations)`
   → `Handle(named handler)`.
2. **Given** the same repo, **When** the item declaration is read, **Then** the scope appears as a middleware
   carrying only the scope and optional tags (`items:write` with `step-up` on delete). Token validation is inherited
   from the `/v1` group declared in `route/router.go`.
3. **Given** a `fiber` repo and a `gin` repo generated with the same selection, **When** their route declarations are
   compared, **Then** they are identical.
4. **Given** any generated repo, **When** the integration layer is inspected, **Then** no file imports a server
   framework, and the field-style route record and the route-group enumeration no longer exist.

---

### User Story 2 - Behaviour is unchanged (Priority: P1)

A client of a generated service sees exactly the same API as before. That covers the same URLs (`/health`,
`/v1/items`, `/v1/items/:id`, `/internal/v1/items/:id`), the same status codes, scopes, error codes `ITM-01400` …
`ITM-06400`, the same group middleware (trace, error handler, internal API key) and, in worker-only mode, the same
`RTE-01404` answer for API routes.

**Why this priority**: a readability refactor that changes behaviour is a regression. The generated repos' own BDD
suites prove behaviour.

**Independent Test**: the generated repositories' own BDD suites (items, auth, internal, worker, native HTTP
example) pass unchanged for every gated combination.

**Acceptance Scenarios**:

1. **Given** a generated repo of any gated combination, **When** its own validation and BDD suite run, **Then** they
   pass without any change to its feature files.
2. **Given** a repo with the `api` and `worker` entrypoints running in worker mode, **When** an authenticated or
   internal API route is called, **Then** it answers `404` with `RTE-01404` as today, and `/health` still answers.

---

### User Story 3 - Native per-route hook keeps working (Priority: P2)

A developer who attached framework-native per-route handlers (INIT-017 `NativeHttp.Route`) still gets them run
before the route's scope check, receiving that route's scope and tags. They write nothing in the route declarations to make
that happen.

**Why this priority**: an existing extension point must not silently stop firing. It is secondary only because few
repos use it.

**Independent Test**: the generated native HTTP example scenarios (step-up rejected without the native header, scope
echoed) pass for both servers.

**Acceptance Scenarios**:

1. **Given** the native HTTP example is enabled, **When** a `step-up` route is called without the native step-up
   header, **Then** it is rejected by the native handler before the scope check, as today.
2. **Given** a route whose middlewares include a scope check, **When** it is registered, **Then** the native
   per-route handlers for its requirement run immediately before that scope check. Routes without a scope check
   (public, internal) get no per-route native handlers, as today.

---

### User Story 4 - The skills teach the new shape (Priority: P2)

An AI agent asked to add a route reads the generated skills and writes it in the group + verb + middlewares style,
with the token check inherited from the `/v1` group and the scope as a middleware.

**Why this priority**: the skills are law in generated repos. If they described the old record style, agents would
reintroduce it.

**Independent Test**: the generated `rest-router.md` (both servers), `controllers.md`, `dependency-injection.md` and
`replacing-a-client.md` describe the new shape and no longer mention the route record or route-group enumeration.

**Acceptance Scenarios**:

1. **Given** a generated repo, **When** its `rest-router.md` is read, **Then** it shows routes declared on the router a file receives
   and verb → `WithMiddlewares` → `Handle` calls, the scope as a route middleware and authentication as a `/v1` group
   middleware, and states the run order. It does not mention `Requirement:` fields, `routegroup` or `Groups`.

### Edge Cases

- A group's root path is written `""`, not `"/"`. On `gin`, `"/"` under a group registers a trailing-slash path, and
  the bare path then answers `301`. `""` answers the bare path on both servers.
- The same controller call serves two routes (authenticated `GET /v1/items/:id` in `item.go` and internal
  `GET /internal/v1/items/:id` in `item_internal.go`). It is written once as a shared handler function.
- Worker-only mode: the authenticated and internal groups register nothing, but route declarations still call
  `Register` on them without error.
- `--auth none`: authentication and scope middlewares are still written and pass every request through. The native
  per-route hook still receives the requirement.
- An unknown `/v1/...` path without a token: fiber answers `401` (group middleware runs for unmatched paths) and gin
  answers `404`. Neither case is a served route.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Every generated API MUST declare its routes in the framework-free integration route package. A top-level
  integration router (`route/router.go`) registers the public routes on the app and builds the `/v1` and
  `/internal/v1` groups with their group middlewares. Each controller declaration receives only the router it lives
  on and registers its routes there.
- **FR-002**: A neutral router abstraction MUST exist in the integration adapters: `Group(prefix, middlewares...)`
  and the verbs `Get`, `Post`, `Put`, `Patch`, `Delete`. Each verb takes a path and returns a route builder with
  `WithMiddlewares(middlewares...)` and `Handle(handler)`. A route is registered only by `Handle`, so a handler is
  mandatory.
- **FR-003**: Authentication MUST be a `/v1` group middleware that validates the token and puts its claims into the
  request context. A scope validator MUST be offered as a per-route middleware, `Validate(scope, tags...)`, that reads
  those claims. The middleware it returns MUST expose the route requirement (scope and tags).
- **FR-004**: Both server bindings (`fiber`, `gin`) MUST implement the neutral router over the framework's router.
  They MUST build the engine (recovery, native engine hook, native global handlers, CORS) and hand the app to the
  integration router. The group middleware order MUST stay as today: trace, error handler, native group handlers,
  then authentication (`/v1`) or the internal API key (`/internal/v1`).
- **FR-005**: When a route's or sub-group's middleware list contains a scope middleware, the binding MUST insert the
  native per-route handlers (`NativeHttp.Route(requirement)`) immediately before it. Otherwise it inserts none.
- **FR-006**: The field-style route record, the route-group enumeration and the `Groups` type MUST NOT exist. The
  route requirement DTO (`Scope`, `Tags`) and the `NativeHttp` fields MUST stay as they are.
- **FR-007**: Route declarations MUST be identical for `fiber` and `gin` and MUST NOT import a server framework.
- **FR-008**: Behaviour MUST be unchanged for every served route: URLs, methods, statuses, scopes, the `step-up` tag,
  error codes (`AUT-01401`, `AUT-02401`, `AUT-03403`, `AUT-04503`, `AUT-05401`, `ITM-01400` … `ITM-06400`), group
  middleware, the internal API-key check, and worker-mode `RTE-01404`.
- **FR-009**: The generated skills (`rest-router.md` for both servers, `controllers.md`, `dependency-injection.md`,
  `replacing-a-client.md`) MUST document the new shape. The repo's synced `.claude/skills/` MUST match.
- **FR-010**: The golden default output MUST be regenerated on purpose. Every gated combination
  (`make bdd`, `make gate-full`) MUST pass.

### Key Entities

- **Integration router**: the framework-free top-level declaration that builds the groups and registers every
  controller declaration on its router.
- **Route declaration**: the per-controller unit (`item`, `itemInternal`, `health`). It receives its dependencies and
  registers its routes onto the router it is given.
- **Neutral router / route builder**: sub-groups and verbs; a verb's route takes middlewares and is registered by its
  handler.
- **Authentication / scope validator**: the group middleware that validates the token, and the per-route middleware
  that checks a scope (and tags) from the claims.
- **Route requirement**: scope and tags. The scope middleware carries it, and the native per-route hook receives it.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every route in a generated repo can be understood (group, path, middlewares in order, handler) from its
  declaration file alone. Zero files outside the route package need to be opened.
- **SC-002**: Adding an authenticated route takes one verb call in one file. Authorization is one argument of the
  same length and form as a validation.
- **SC-003**: 100% of the generated repos' existing BDD scenarios pass unchanged across all gated combinations.
- **SC-004**: The route declarations of a `fiber` repo and a `gin` repo generated with the same selection differ by
  0 bytes.

## Assumptions

- The initializr CLI's own command contracts (`route.Generate`, `route.Catalog`, the CLI half of INIT-018) are out
  of scope and stay as they are.
- The engine (recovery, native engine hook, native global handlers, CORS) stays in the server binding. Groups and
  their middleware are declared in the integration router; native group handlers reach it as one neutral middleware
  per group.
- `NativeHttp` keeps its fields and semantics. Only how the binding finds a route's requirement changes: it reads it
  from the scope middleware instead of a record field.
