# Research: INIT-027 deploy artifacts for lambda

Every decision below is settled; none is left to the implementer.

## R1 — Does the option need initializr code changes?

- **Decision**: No. Add `deploy` to the `lambda` runtime row's `options` in `templates/go/catalog.json`.
- **Rationale**: `internal/integration/renderer/source.go` already adds `options/<name>/<value>/` and
  `claude/skills/options/<name>/<value>/` for every resolved option, and ignores a missing directory
  (`fs.ErrNotExist` in `renderSource`), so `deploy=none` needs no directory. `GenerationRequest.Validate` rejects an
  option no selected block offers ("option \"deploy\" is not offered by the selected blocks") and unknown values
  ("unknown deploy \"x\": use one of none, lambda-cloudformation"). The CLI flag is declared once in
  `internal/integration/entrypoint/route/generate.go` (`{Name: "deploy", Flag: "deploy", Option: "deploy", …}`) — the
  only Go line added, same shape as `server`/`auth`. MCP takes it through `options`.
- **Alternatives**: a new top-level request field — rejected, duplicates the option machinery.

## R1a — Lockfile atoms for a dependency-free option

- **Decision**: `BlockOption` (domain `internal/domain/entity/block_option.go`, persistence model
  `internal/integration/persistence/model/block_option.go`) gains `DependencyNeutral bool` (`json:"dependencyNeutral"`).
  `GenerationRequest` records the resolved neutral option names (`NeutralOptions []string`) while it resolves options
  from the catalog; `renderContext.lockBase()` (`internal/integration/renderer/render_context.go`) skips them; the
  lockfile script's `optionAssignments` skips neutral options when building atoms.
- **Rationale**: the lock base today appends every non-instance option (`lockBase()`), so `deploy` would create
  `…deploy-none` and `…deploy-lambda-cloudformation` copies of every lambda atom with identical content.
- **Alternatives**: accept duplicated atoms (lockfile bloat, slower `make templates-gomod`); hard-code `deploy` in the
  renderer (a special case the next neutral option would repeat).

## R2 — Final image base

- **Decision**: `FROM scratch` (owner). Final stage: `COPY --from=build /etc/ssl/certs/ca-certificates.crt
  /etc/ssl/certs/`, `COPY --from=build /out/bootstrap /bootstrap`, `USER 65534:65534`, `ENTRYPOINT ["/bootstrap"]`.
- **Rationale**: the Go binary built with `aws-lambda-go` and `-tags lambda.norpc` is itself the Runtime API client, so
  Lambda needs nothing else in the image. TLS to AWS APIs needs the CA bundle; time zones come from `-tags timetzdata`.
  Lambda ignores `USER` but it keeps local `docker run` non-root.
- **Alternatives**: alpine (shell + apk, larger, owner rejected); distroless static (equivalent but an extra registry
  dependency); `public.ecr.aws/lambda/provided:al2023` (has the RIE, ~100 MB+).

## R3 — Cross-architecture build without emulation

- **Decision**: `FROM --platform=$BUILDPLATFORM golang:1.27.4 AS build` (the generated toolchain version), then
  `CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -tags "lambda.norpc timetzdata" -ldflags "-s -w" -o
  /out/bootstrap ./cmd/server`. `make image` runs `docker build --platform linux/arm64 -t <name>:local .`.
- **Rationale**: the builder runs natively on amd64 CI and arm64 laptops; the scratch stage has no `RUN`, so no QEMU.
  `golang:<ver>` is Debian-based and ships `/etc/ssl/certs/ca-certificates.crt`.
- **Alternatives**: building on the target platform — needs QEMU on CI.

## R4 — Binary and run mode

- **Decision**: `./cmd/server`, `RUN_MODE=lambda` set as a fixed function environment variable (INIT-024 contract,
  confirmed by its session 2026-12-06).

## R5 — cfn-lint installation

- **Decision**: `make setup` runs `python3 -m venv .tools/cfn-lint && .tools/cfn-lint/bin/pip install --quiet
  cfn-lint==1.61.0`; `make lint-template` runs `.tools/cfn-lint/bin/cfn-lint cloudformation/template/cloudformation.yml`
  (fails on errors and warnings — cfn-lint's non-zero exit for W-level findings is kept); `.tools/` is git-ignored
  (only with the option).
- **Rationale**: works on macOS (Homebrew Python blocks global pip, PEP 668) and ubuntu-latest with only `python3`;
  pinned like the Go tools in `setup`; the gate's `git status --porcelain` stays empty.
- **Alternatives**: `pipx` (not on every machine), `pip install --user` (PEP 668), a Docker image (validate must not
  need Docker).

## R6 — Parameter file format

- **Decision**: `[{"ParameterKey": "...", "ParameterValue": "..."}]`, files `dev.json` and `prod.json`, used with
  `aws cloudformation create-stack|update-stack --parameters file://cloudformation/parameters/dev.json`.
- **Rationale**: the native CloudFormation CLI format; no extra tooling.

## R7 — Origin-secret check placement

- **Decision**: `origin_secret.go` in `internal/integration/entrypoint/middleware/` mirroring `api_key.go`; dependency
  getter `entrypoint.GetOriginSecret()` passing a settings function that reads `properties.Properties().OriginSecret`
  on each request (`Properties()` builds from the environment on every call, and the generated BDD suite starts the
  app once per run and resets the environment per scenario — `resetEnv` in `step_definitions_test.go.tmpl`), so the
  check can be switched per scenario; the router constructors in both
  servers take it as a parameter and install it with `app.Use(middleware.{Fiber,Gin}Middleware(r.originSecret))`
  immediately before CORS; rejection `errs.ForbiddenError("invalid origin", "AUT-06403")`.
- **Rationale**: same pattern as the existing global CORS and the internal API key; constant-time compare; disabled
  when the secret is empty so local runs and BDD without it are unaffected.

## R8 — IAM action sets

- **Decision**: dynamodb GetItem, PutItem, UpdateItem, DeleteItem, Query, DescribeTable on table + `index/*`
  (INIT-025 session, 2026-12-06: production calls GetItem, UpdateItem, Query on GSI1, TransactWriteItems of
  Put/Update/Delete — authorized through the per-item actions — and DescribeTable for the health check; no Batch*,
  no Scan);
  s3 Get/Put/DeleteObject on `bucket/uploads/*` and `bucket/items/*` + ListBucket on the bucket (INIT-026 session,
  2026-12-06: only those prefixes are written; ListBucket lets HeadObject return 404 instead of 403);
  sqs SendMessage on events queue; Receive/Delete/GetQueueAttributes/ChangeMessageVisibility on commands queue; logs
  CreateLogStream/PutLogEvents on the function's log group ARN (`…:log-group:/aws/lambda/<fn>:*`).
- **Rationale**: the minimum each block's adapter calls (INIT-025/026 issue scope: Get/Put/Update/Delete/Query/
  conditional/transact; presign PUT/GET, Head, Copy, Delete — CopyObject needs GetObject on source + PutObject on target).

## R9 — dynamodb / s3 fragments and merge order

- **Decision**: the template is one `cloudformation.yml.tmpl` with `[[- if has "dynamodb"]]` / `[[- if has "s3"]]`
  sections (resources, IAM statement, parameters, outputs). Whichever of INIT-027 and INIT-025 (resp. INIT-026) merges
  second writes that section, its `generate_deploy.feature` scenarios and its `@gate_full` row. If both are on `main`
  when INIT-027 is implemented, INIT-027 writes them. The section names its keys from the block's own constants (table
  key names, GSI name, TTL attribute) as INIT-025 defines them.
- **Rationale**: owner decision (parallel work); `has` returns false for blocks that do not exist yet, so the template
  renders without them.

## R10 — Gate combinations

- **Decision**: `test/integration/features/gate/lambda_deploy_gate.feature`, a Scenario Outline running
  `make setup`, `make validate`, `git status --porcelain` (empty), `make bdd`, `docker build --platform linux/arm64 -t
  orders:gate .`. `@gate`: `--runtime lambda --deploy lambda-cloudformation --entrypoint api,worker --with sqs`.
  `@gate_full`: `--runtime lambda --deploy lambda-cloudformation`; `--runtime lambda --deploy lambda-cloudformation
  --server gin --auth none --with postgres,redis,otel,http-client`; and (R9) `--runtime lambda --deploy
  lambda-cloudformation --with dynamodb,s3`.
- **Rationale**: owner decision (docker build in gate); one fast row in `@gate`, breadth in `gate-full`.
