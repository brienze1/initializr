# Research: INIT-004 Remote repo creation

Every decision below was settled from the code on `origin/main` (d36cf13), the architecture skills, the
constitution, or the user's answers in `spec.md` → Clarifications. Nothing is open.

## R1. Git implementation: go-git library, not the `git` binary

- **Decision**: `github.com/go-git/go-git/v5` (v5.19.4) for init, add, commit, remote and push.
- **Rationale**: The token stays in process memory (`transport/http.BasicAuth{Username: "x-access-token", Password:
  token}`, attached only to `https://` URLs) and never reaches `.git/config`, the remote URL, child-process argv or env (FR-005, constitution VI).
  HTTPS pushes need no `git` binary, so the Homebrew binary stays self-contained (constitution I). A spike
  (2026-12-02) confirmed `PlainInitWithOptions` with `DefaultBranch: refs/heads/main`, `Worktree.Add`/`Commit`
  and `Push` with an explicit refspec all work. `config.LoadConfig(config.GlobalScope)` reads the user's global
  identity (FR-015). Files are staged with `AddOptions{Path, SkipStatus: true}`; a plain `Add` recomputes the
  worktree status for every file (O(n²), measured ~2 s for the default repo vs ~0.2 s).
- **Spike finding**: a push to a **local path** remote (`file` transport) runs the `git-receive-pack` binary. Only the
  BDD fake remote (a local bare repo) uses that path; `git` is installed on dev machines and on the CI runner
  (`ubuntu-latest`). The production path (HTTPS to github.com) is pure Go.
- **Alternatives rejected**: shelling out to `git`, which would put the token in argv or env (`-c http.extraHeader`,
  `GIT_CONFIG_*`) and add a runtime dependency; `git` credential helpers, which can write to disk.

## R2. GitHub API client: `net/http` webservice, not go-github

- **Decision**: a `githubWebservice` in `internal/integration/webservice/github.go` on an injected `*http.Client`
  (30 s timeout, FR-017), with request and response DTOs in `internal/integration/webservice/dto/`.
- **Rationale**: Only four endpoints are needed (`GET /user`, `GET /repos/{o}/{n}`, `POST /user/repos` or
  `POST /orgs/{o}/repos`, `DELETE /repos/{o}/{n}`). `webservices.md` requires an injected HTTP client, URLs read
  inline from properties, DTO constructors and `ToEntity()`, and error codes at origin. A thin `net/http` client
  meets all of that with no new dependency.
- **Alternatives rejected**: `google/go-github`, a large dependency whose types would leak into DTO mapping, for
  four calls.

## R3. Where does the token come from?

- **Decision**: `properties.Properties().GitHub.Token()` reads `GH_TOKEN`, then `GITHUB_TOKEN`, on every call
  (properties Rule 2). `properties.Properties().GitHub.ApiURL` reads `INITIALIZR_GITHUB_API_URL` and defaults to
  `https://api.github.com`. The webservice and the git persistence read them inline (properties Rule 4/4b).
- **Rationale**: Properties never enter entities, DTOs or logged structs. Every logger call logs entities and
  DTOs, so the token can't be logged. The `Authorization` header is set in the webservice and never logged.
- **Precedence**: `GH_TOKEN` first, the same as the GitHub CLI (spec edge case).

## R4. Domain entry without touching `generation_request.go`

- **Decision**: a new `entity.PublicationRequest` (own file) carries `Git`, `Repository` (`RepositoryName`),
  `Visibility` and `DryRun`, and owns `Normalize`, `Validate`, `ShouldCommit`, `ShouldPublish`,
  `ConflictsWith(target)` and `ResultFor(commit, remote)`. `GenerateProjectService.Generate(ctx, request, publication)`
  takes it as a second parameter. Field-name constants `FieldGit`, `FieldGitHub` and `FieldVisibility` live in the
  new file.
- **Rationale**: The user put `generation_request.go` off-limits (INIT-011 is reworking it). A separate entity keeps
  the remote concern self-contained and the change additive.
- **Result**: `entity.GenerationResult` gains one field, `Publication PublicationResult`, which is additive. A zero
  `PublicationResult` means none was requested, and the DTO omits it.

## R5. Error class `remote`

- **Decision**: a new `pkg/errs.RemoteError(err, description, code, details...)` with HTTP status 502 (Bad
  Gateway). `errorclass.GetErrorClass(502)` returns the new `errorclass.Remote` ("remote"), and
  `exitCodeFor(Remote)` returns 5. A missing token is `BadRequestError` (invalid_input, exit 2). An existing repo,
  or a target that is already a git repo, is `ConflictError` (target_conflict, exit 3).
- **Rationale**: This is the user's decision. It follows the existing status-to-class mapping (400/409/507/other).
- **Enriching an error with cleanup details**: a new `errs.WithDetails(err BaseError, details ...ErrorDetails)
  BaseError` returns the same code, class and message with extra details appended. Only the integration layer
  calls it (the GitHub webservice's `Delete`, which receives the failure that caused the cleanup), so the service
  never wraps errors (services.md Rule 7).

## R6. Error codes (unique, at origin; INIT-004 uses NN 40–49 to avoid colliding with INIT-011's new codes)

| Code | Class | Where | When |
|---|---|---|---|
| INIT-40400 | invalid_input | `validation/publication_validator.go` | invalid `--github` / `--visibility` (all field errors in details) |
| INIT-41400 | invalid_input | `webservice/github.go` (`FindAccount`) | no `GH_TOKEN` / `GITHUB_TOKEN` |
| INIT-40409 | target_conflict | `validation/publication_validator.go` (`CheckTarget`) | target already contains `.git` |
| INIT-41409 | target_conflict | `webservice/github.go` (`EnsureAvailable`) | `GET /repos/{o}/{n}` → 200 |
| INIT-42409 | target_conflict | `webservice/github.go` (`Create`) | create → 422 "name already exists" |
| INIT-40502 | remote | `webservice/github.go` | any call → 401 (token rejected) |
| INIT-41502 | remote | `webservice/github.go` (`FindAccount`) | transport error / unexpected status |
| INIT-42502 | remote | `webservice/github.go` (`EnsureAvailable`) | transport error / unexpected status |
| INIT-43502 | remote | `webservice/github.go` (`Create`) | transport error / unexpected status (403 → message names the missing permission) |
| INIT-44502 | remote | `persistence/git.go` (`Commit`) | init/add/commit failed |
| INIT-45502 | remote | `persistence/git.go` (`Push`) | remote add / push failed |
| INIT-46502 | remote | `webservice/github.go` (`Find`) | 200 with an unreadable body |
| INIT-47502 | remote | `webservice/github.go` (`Create`) | 201 with an unreadable body |
| INIT-41500 | internal | `webservice/github.go` (`Create`) | request body could not be encoded |
| INIT-42500 / INIT-43500 | internal | `webservice/github.go` (`Delete`) / `persistence/target.go` (`Restore`) | the cause handed to the cleanup is not a coded error (never expected) |

A malformed `INITIALIZR_GITHUB_API_URL` surfaces as the calling step's transport failure (`remote`).

The rollback and cleanup outcomes are reported as details on the original error, not as errors of their own — each
added by the integration component that performed it (`RestoreTarget.Restore(…, cause) error` adds `dir`,
`DeleteRepository.Delete(…, cause) error` adds `remoteCleanup`, both via `errs.WithDetails`):
`{"field": "remoteCleanup", "message": "deleted acme/orders"}` or `"failed: delete acme/orders by hand"`. Local
rollback adds `{"field": "dir", "message": "rolled back"}`.

## R7. Local rollback after a successful write

- **Decision**: a new use case `RestoreTarget.Restore(ctx, target TargetState, files []GeneratedFile, cause error) error`, implemented
  by `targetPersistence`. It removes every generated file the target did not contain, then `.git` when the target
  had no `.git` entries, then generated directories that are now empty, bottom-up, and finally the target
  directory itself when `!target.Exists`. Pre-existing files are never touched. Removal is best-effort (like
  `trackingWriter.rollback`); it returns `cause` enriched with `dir: rolled back`.
- **Rationale**: `TargetState.Entries` (captured before writing) tells which paths pre-existed, so the restore is
  deterministic and needs no state from the writer. The existing write rollback (`INIT-03507`) stays as it is.
  Files that `--force` overwrote can't be restored; this is the same documented limit as today.

## R8. Order of operations (fail early, write late)

1. Normalize and validate the generation request (existing) and the publication request (`ValidatePublication.Validate`).
2. Inspect the target (existing), then `ValidatePublication.CheckTarget` (a `.git` conflict).
3. When `--github` is given: `FindAccount` (token present and accepted), then `EnsureAvailable` (repo name free).
4. Render (existing). Dry run → return the plan plus `publication.ResultFor("", RemoteRepository{})`.
5. Write (existing). Then `Commit` → `Create` → `Push`. Each failure runs `Restore`. Failures after `Create` also
   run `Delete`, which returns the cause enriched with the cleanup outcome.

So every error class except `remote`-after-write happens before anything touches the disk or GitHub.

## R9. Owner: user or organization

- **Decision**: `RepositoryName.IsOwnedBy(account)` compares case-insensitively. True → `POST /user/repos`, false →
  `POST /orgs/{owner}/repos`. A 404 from the org endpoint (no such org, or no access) is `remote` INIT-43502 with
  the message "organization <owner> not found or not accessible".

## R10. BDD fakes

- **Decision**: add a generic `test/integration/mock/api.go` (`ApiMock`, per `mock-api.md`): an `httptest` server
  with canned responses per method+path, plus recording of requests (method, path, headers, body). The scenario
  sets `INITIALIZR_GITHUB_API_URL` to the mock URL through the new `{{api}}` placeholder. The fake remote is a bare
  repo created by the existing step `I run "git init --bare remote.git" in "."`, and the canned create response's
  `clone_url` points at `{{root}}/remote.git`.
- **Rationale**: Only the outermost boundary is faked (constitution IV). The real binary runs as a subprocess and
  never touches GitHub.

## R11. Label seeding

- **Decision**: out of scope (spec Assumptions). It would be a fourth write with its own rollback path, and the
  issue marks it optional.
