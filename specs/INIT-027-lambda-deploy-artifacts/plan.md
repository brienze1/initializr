# Implementation Plan: Deploy artifacts for lambda — scratch image and CloudFormation with retained data

**Branch**: `init-027` | **Date**: 2026-12-06 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/INIT-027-lambda-deploy-artifacts/spec.md`

## Summary

Add the option `deploy` (`none` | `lambda-cloudformation`) to the `lambda` **runtime** block INIT-024 introduces. With
`lambda-cloudformation`, the existing option-overlay mechanism (`templates/go/options/<name>/<value>/`, rendered by
`internal/integration/renderer/source.go`) adds a scratch-based `Dockerfile`, `.dockerignore`, a CloudFormation
template with per-block resources and least-privilege IAM, two parameter files, a deploy skill and an origin-secret
middleware. A few base templates gain `[[if eq (option "deploy") "lambda-cloudformation"]]` sections (Makefile,
README, CLAUDE.md, `.env.example`, `.gitignore`, properties, router + its dependency getter). **No initializr Go
code changes** beyond two small generic ones: the CLI input declaration (R1) and a `dependencyNeutral` option flag
that keeps `deploy` out of lockfile atom keys (R1a: domain `BlockOption`, persistence model, `GenerationRequest`,
renderer `lockBase`, `scripts/lockfiles`). Rendering, validation and the MCP key already handle block options
generically.

Implementation starts once INIT-024 is on `main` (hard dependency). The dynamodb/s3 fragments are written by whichever
of INIT-027 / INIT-025 / INIT-026 merges second (research R9).

## Technical Context

**Language/Version**: Go (initializr, go.mod of this repo); generated repos `go 1.26.0` / toolchain `go1.27.4`
(`templates/go/base/go.mod.tmpl`).

**Primary Dependencies**: none new in initializr. Generated repo: no new Go module (origin check is stdlib
`crypto/subtle`); build tooling `cfn-lint==1.61.0` in a repo-local venv; Docker with BuildKit for `make image`.

**Storage**: N/A (template files).

**Testing**: initializr Godog BDD (`test/integration/`) — file/content assertions in `make bdd-fast`; generated-repo
gate (`@gate` / `@gate_full`) runs `make setup`, `make validate` (incl. cfn-lint), `make bdd` and `docker build`.
Generated repo BDD gets an origin-secret feature.

**Target Platform**: generated image `linux/arm64`, AWS Lambda (container image). Gate on `ubuntu-latest` (amd64);
cross-compilation, no emulation (research R3).

**Project Type**: CLI code generator — template payload change.

**Performance Goals**: image build in the gate < 3 min on CI; final image ≈ binary size (+≈220 KB CA bundle).

**Constraints**: default output byte-identical (golden); `make validate` in a generated repo needs no Docker; no
credentials in output; vendor-neutral names.

**Scale/Scope**: 1 catalog option + 1 option flag (5 small Go edits), ~8 new template files, ~9 conditional edits of existing templates, 1 skill, 3 BDD
feature files in initializr + 1 in the generated repo overlay.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- [x] **I. Agent-first CLI** — ✅ `--deploy` is a block option: flag, MCP `options.deploy`, structured errors and dry
  run come from the existing machinery; generating still needs no container runtime (only the generated repo's
  `make image` and the gate use Docker).
- [x] **II. Green on arrival** — ✅ new `@gate` row (`--runtime lambda --deploy lambda-cloudformation --entrypoint
  api,worker --with sqs`) and `@gate_full` rows (`--entrypoint api`; `--server gin --auth none --with postgres,redis,otel,http-client`; and `dynamodb,s3` once those
  blocks are on `main`) run setup, validate (cfn-lint), bdd and `docker build`.
- [x] **III. Architecture skills** — ✅ origin-secret check is an Integration·In middleware
  (`internal/integration/entrypoint/middleware/origin_secret.go`, like `api_key.go`), wired in Infrastructure
  (dependency getter + router `app.Use`), settings in `internal/infra/properties`. No other generated Go code.
- [x] **IV. BDD-first** — ✅ feature files listed below, red first; generated-repo origin check covered by its own BDD
  feature driving real HTTP through the app; nothing mocked but env.
- [x] **V. Only what was selected** — ✅ everything lives in the `deploy/lambda-cloudformation` overlay or behind
  `option "deploy"` conditionals; per-block template sections behind `has "<block>"`; `deploy=none` adds nothing.
- [x] **VI. No secrets** — ✅ `NoEcho` parameters without defaults; parameter files hold empty strings for them;
  `.env.example` keeps `ORIGIN_SECRET=` empty.

## Project Structure

### Documentation (this feature)

```text
specs/INIT-027-lambda-deploy-artifacts/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── cli-option.md
│   ├── container-image.md
│   ├── cloudformation-template.md
│   └── origin-secret.md
├── checklists/
└── tasks.md
```

### Source Code (repository root)

```text
templates/go/
├── catalog.json                                   ← `lambda` runtime row (INIT-024) gains option `deploy`
├── base/
│   ├── .gitignore → .gitignore.tmpl               ← `.tools/` only with the option (rename keeps default output)
│   ├── .env.example.tmpl                          ← ORIGIN_SECRET_HEADER / ORIGIN_SECRET with the option
│   ├── Makefile.tmpl                              ← setup installs cfn-lint venv; validate runs lint-template; image
│   ├── README.md.tmpl                             ← "Deploy" section with the option
│   └── internal/infra/properties/properties.go.tmpl ← OriginSecret{Header, Value} with the option
├── claude/root/CLAUDE.md.tmpl                     ← deploy skill row with the option
├── claude/skills/options/deploy/lambda-cloudformation/
│   └── deploy-lambda-cloudformation.md            ← FR-020
├── options/deploy/lambda-cloudformation/
│   ├── Dockerfile.tmpl                            ← FR-005/006
│   ├── .dockerignore                              ← FR-007
│   ├── cloudformation/template/cloudformation.yml.tmpl   ← FR-009…FR-017, FR-019
│   ├── cloudformation/parameters/dev.json.tmpl    ← FR-018
│   ├── cloudformation/parameters/prod.json.tmpl   ← FR-018
│   ├── internal/integration/entrypoint/middleware/origin_secret.go.tmpl ← FR-021
│   ├── internal/infra/dependency/entrypoint/origin_secret.go.tmpl      ← getter
│   └── test/integration/features/origin/origin_secret.feature          ← generated BDD
└── options/server/{fiber,gin}/internal/infra/
    ├── server/router/router.go.tmpl               ← `originSecret adapter.Middleware` field; app.Use before CORS
    └── dependency/server/router.go.tmpl           ← passes entrypoint.GetOriginSecret()

test/integration/features/
├── generate/generate_deploy.feature               ← option, files, content per selection, retention, IAM, secrets
├── generate/generate_vendor_neutrality.feature    ← + a lambda-cloudformation example row
└── gate/lambda_deploy_gate.feature                ← setup, validate (cfn-lint), bdd, docker build

templates/go/modules/                               ← `make templates-gomod` (new option value → atoms; no new module)
```

**Structure Decision**: template-payload feature on the existing overlay mechanism. initializr's own layers are
untouched (verified in research R1); the generated repo gains one Integration·In middleware and its Infrastructure
wiring. Block order for implementation: Tests (red) → Templates·Integration·In → Templates·Infrastructure →
Templates·Build/deploy artifacts → catalog → Tests (green) → Build (lockfiles, skills sync).

## Complexity Tracking

No constitution violations.
