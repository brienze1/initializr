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

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Read a route top to bottom (Priority: P1)

A developer opens the item route declaration of a generated repository. Each route reads as: the group it belongs
to, the verb, the path, then the middlewares in the order they run (authorization with its scope and tags, path and
payload validations with their error codes), then the handler that calls the controller. Nothing in that file
mentions a server framework, and the developer never has to open the server binding to know what runs.

**Why this priority**: it is the whole point of the issue. Readability of the route declarations is the problem
being solved.

**Independent Test**: generate a repository for each server and inspect the item declaration. It is written as
group + verb + middlewares, it has no field-style route records, it imports no framework, and it is byte-identical
between `fiber` and `gin`.

**Acceptance Scenarios**:

1. **Given** a generated repo (`fiber` or `gin`), **When** the item declaration is read, **Then** the authenticated
   item routes are registered on an `/items` sub-group of the authenticated group with verb calls (`Post`, `Get`,
   `Put`, `Delete`). Each call lists its authorization, then its validations, then its handler.
2. **Given** the same repo, **When** the item declaration is read, **Then** authorization appears as a middleware
   argument carrying only the scope and optional tags (`items:write` with `step-up` on delete). There is no separate
   requirement field or record.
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
before authorization, receiving that route's scope and tags. They write nothing in the route declarations to make
that happen.

**Why this priority**: an existing extension point must not silently stop firing. It is secondary only because few
repos use it.

**Independent Test**: the generated native HTTP example scenarios (step-up rejected without the native header, scope
echoed) pass for both servers.

**Acceptance Scenarios**:

1. **Given** the native HTTP example is enabled, **When** a `step-up` route is called without the native step-up
   header, **Then** it is rejected by the native handler before authorization, as today.
2. **Given** a route whose middlewares include an authorization, **When** it is registered, **Then** the native
   per-route handlers for its requirement run immediately before that authorization. Routes without an authorization
   (public, internal) get no per-route native handlers, as today.

---

### User Story 4 - The skills teach the new shape (Priority: P2)

An AI agent asked to add a route reads the generated skills and writes it in the group + verb + middlewares style,
with authorization as a middleware.

**Why this priority**: the skills are law in generated repos. If they described the old record style, agents would
reintroduce it.

**Independent Test**: the generated `rest-router.md` (both servers), `controllers.md`, `dependency-injection.md` and
`replacing-a-client.md` describe the new shape and no longer mention the route record or route-group enumeration.

**Acceptance Scenarios**:

1. **Given** a generated repo, **When** its `rest-router.md` is read, **Then** it shows routes declared with a group
   and verb calls, authorization as the first middleware argument, and states the run order. It does not mention
   `Requirement:` fields or `routegroup`.

### Edge Cases

- A group's root path is written `""`, not `"/"`. On `gin`, `"/"` under a group registers a trailing-slash path, and
  the bare path then answers `301`. `""` answers the bare path on both servers.
- The same handler serves two routes (authenticated `GET /v1/items/:id` and internal `GET /internal/v1/items/:id`).
  It is declared once as a helper and registered twice.
- Worker-only mode: the authenticated and internal groups register nothing, but route declarations still call
  `Register` on them without error.
- `--auth none`: authorization middleware is still written in the routes and passes every request through. The
  native per-route hook still receives the requirement.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: Every generated API MUST declare its routes in the framework-free integration route package, one
  declaration per controller. Each declaration registers its routes on the groups it receives, by calling a group or
  sub-group verb (`Get`, `Post`, `Put`, `Patch`, `Delete`) with the path followed by the route's middlewares in run
  order and the handler last.
- **FR-002**: A neutral router abstraction MUST exist in the integration adapters. It offers sub-groups (with
  optional group middlewares) and the five verbs, each taking a path and an ordered list of neutral middlewares.
- **FR-003**: The authorization validator MUST be invoked from a route as a middleware, taking a scope and optional
  tags (`Validate(scope, tags...)`). The middleware it returns MUST expose the route requirement (scope and tags) so
  the server binding can find it.
- **FR-004**: Both server bindings (`fiber`, `gin`) MUST implement the neutral router. They MUST build the public
  (root), authenticated (`/v1`) and internal (`/internal/v1`) groups with exactly today's group middleware and order,
  then hand those groups to every route declaration.
- **FR-005**: When a route's middleware list contains an authorization, the server binding MUST insert the native
  per-route handlers (`NativeHttp.Route(requirement)`) immediately before it, the same when such a middleware is given to a sub-group. Otherwise it inserts none.
- **FR-006**: The field-style route record (`type Route struct`) and the route-group enumeration (`enums.RouteGroup`,
  `routegroup`) MUST be removed. The route requirement DTO (`Scope`, `Tags`) and the `NativeHttp` fields MUST stay
  as they are.
- **FR-007**: Route declarations MUST be identical for `fiber` and `gin` and MUST NOT import a server framework.
- **FR-008**: Behaviour MUST be unchanged: URLs, methods, statuses, scopes, the `step-up` tag, error codes
  `ITM-01400` … `ITM-06400`, group middleware, the internal API key check, and worker-mode `RTE-01404`.
- **FR-009**: The generated skills (`rest-router.md` for both servers, `controllers.md`, `dependency-injection.md`,
  `replacing-a-client.md`) MUST document the new shape. The repo's synced `.claude/skills/` MUST match.
- **FR-010**: The golden default output MUST be regenerated on purpose. Every gated combination
  (`make bdd`, `make gate-full`) MUST pass.

### Key Entities

- **Route declaration**: the per-controller unit in the integration route package. It receives its dependencies
  (controller, authorization validator, validators) and registers its routes onto the groups.
- **Groups**: the three neutral routers (public, authenticated, internal) handed to every declaration.
- **Neutral router**: sub-groups and verbs over neutral middlewares, implemented by each server binding.
- **Route requirement**: scope and tags. Authorization carries it, and the native per-route hook receives it.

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
- Group construction and group middleware stay in the server binding (infrastructure), because they mix neutral and
  framework-native handlers. Route declarations only receive the groups.
- `NativeHttp` keeps its fields and semantics. Only how the binding finds a route's requirement changes: it reads it
  from the authorization middleware instead of a record field.
