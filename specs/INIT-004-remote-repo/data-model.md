# Data Model: INIT-004 Remote repo creation

Everything here is new and goes in new files, except the additive changes to `GenerationResult` and `TargetState`
(both noted below). `generation_request.go` is not touched.

## Domain (`internal/domain/`)

### enums.Visibility (`enums/visibility.go`, `enums/visibility/value.go`)

| Value | Meaning |
|---|---|
| `visibility.Private` = `"private"` | default when `--github` is given without `--visibility` |
| `visibility.Public` = `"public"` | |
| `visibility.Unknown` = `"unknown"` | anything else; fails validation |

`GetVisibility(s)` is case-insensitive. Methods: `String()`, `Equals(s)`, `IsPrivate()`.

### entity.RepositoryName (`entity/repository_name.go`)

| Field | Type | Notes |
|---|---|---|
| `Value` | string | raw `--github` input, trimmed |

Methods:
- `IsEmpty() bool`
- `Owner() string`, `Name() string`: split on the single `/`
- `FullName() string`: `owner/name`
- `Validate() []FieldError`: field `github`. Exactly one `/`. Owner: 1–39 characters, `[A-Za-z0-9-]`, no leading or trailing `-`, no `--`. Name
  matches `^[A-Za-z0-9._-]{1,100}$` and is not `.` or `..`.
- `IsOwnedBy(account Account) bool`: `strings.EqualFold(Owner(), account.Login)`

### entity.Account (`entity/account.go`)

| Field | Type | Notes |
|---|---|---|
| `Login` | string | the token's user |

### entity.RemoteRepository (`entity/remote_repository.go`)

| Field | Type | Notes |
|---|---|---|
| `FullName` | string | `owner/name` as GitHub returned it |
| `URL` | string | web URL (`html_url`) |
| `CloneURL` | string | push URL (`clone_url`): HTTPS on GitHub, a local bare path in the BDD fake |

Method: `IsCreated() bool` (`FullName != ""`).

### entity.PublicationRequest (`entity/publication_request.go`)

| Field | Type | Notes |
|---|---|---|
| `Repository` | RepositoryName | `--github` |
| `Visibility` | string | raw `--visibility`; `""` = not given |
| `Git` | bool | `--git` |

Constants: `FieldGit = "git"`, `FieldGitHub = "github"`, `FieldVisibility = "visibility"`, `DefaultBranch = "main"`,
`CommitMessage = "Initial commit from initializr"`.

Methods:
- `Normalize()`: trims `Repository.Value`, lowercases and trims `Visibility`, and sets `Git = true` when
  `ShouldPublish()` (FR-002 "implies").
- `Validate() []FieldError`: `Repository.Validate()` when given. `visibility` must be `private` or `public` when
  given, and is invalid without `--github` ("requires --github").
- `ShouldCommit() bool`: `Git`
- `ShouldPublish() bool`: `!Repository.IsEmpty()`
- `RequestedVisibility() enums.Visibility`: private when `""`
- `ConflictsWith(target TargetState) bool`: `ShouldCommit() && target.IsRepository()`
- `IsPrivate() bool`
- `ResultFor(commit string, remote RemoteRepository) PublicationResult`: empty without `--git`; branch `main` +
  commit; with `--github` also repository, visibility and URL — `remote.URL` and `pushed: true` once the repository
  was created and pushed, otherwise `https://github.com/<owner>/<name>` and `pushed: false` (dry run)

### entity.PublicationResult (`entity/publication_result.go`)

| Field | Type | Notes |
|---|---|---|
| `Branch` | string | `main`; `""` = no publication requested |
| `Commit` | string | 40-hex SHA; `""` in dry run |
| `Repository` | string | `owner/name`; `""` = no `--github` |
| `Visibility` | string | |
| `URL` | string | |
| `Pushed` | bool | |

Methods: `HasGit() bool` (`Branch != ""`), `HasGitHub() bool` (`Repository != ""`).

### Additive changes to existing entities

- `entity.GenerationResult` gets `Publication PublicationResult` and `WithPublication(PublicationResult)`.
- `entity.TargetState` gets `IsRepository() bool`: true when any entry is `.git` or starts with `.git/`.

## Application (`internal/application/`)

New use cases, one file each, domain types only:

| Use case | Method | Implemented by |
|---|---|---|
| `ValidatePublication` | `Validate(ctx, PublicationRequest) (PublicationRequest, error)`; `CheckTarget(ctx, PublicationRequest, TargetState) error` | `validation.publicationValidator` |
| `FindAccount` | `Find(ctx) (Account, error)` | `webservice.githubWebservice` |
| `EnsureRepositoryAvailable` | `EnsureAvailable(ctx, RepositoryName) error` | `webservice.githubWebservice` |
| `CreateRepository` | `Create(ctx, PublicationRequest, Account) (RemoteRepository, error)` | `webservice.githubWebservice` |
| `DeleteRepository` | `Delete(ctx, RemoteRepository, cause error) error` (returns `cause` enriched with the cleanup outcome) | `webservice.githubWebservice` |
| `CommitProject` | `Commit(ctx, TargetState, []GeneratedFile) (string, error)` | `persistence.gitPersistence` |
| `PushProject` | `Push(ctx, TargetState, RemoteRepository) error` | `persistence.gitPersistence` |
| `RestoreTarget` | `Restore(ctx, TargetState, []GeneratedFile, cause error) error` (returns `cause` enriched with `dir: rolled back`) | `persistence.targetPersistence` |

`adapter.GenerateProjectService.Generate(ctx, GenerationRequest, PublicationRequest) (GenerationResult, error)`.

## Integration (`internal/integration/`)

- `adapter/github_webservice.go`: `GitHubWebservice` embeds FindAccount, EnsureRepositoryAvailable,
  CreateRepository and DeleteRepository.
- `adapter/git_persistence.go`: `GitPersistence` embeds CommitProject and PushProject.
- `adapter/publication_validator.go`: `PublicationValidator` embeds ValidatePublication.
- `adapter/target_persistence.go`: also embeds `usecase.RestoreTarget`.
- `webservice/dto/account.go`: `Account{Login string \`json:"login"\`}` + `ToEntity()`.
- `webservice/dto/repository.go`: `Repository{FullName, HTMLURL, CloneURL}` (json `full_name`, `html_url`,
  `clone_url`) + `ToEntity()`.
- `webservice/dto/create_repository_request.go`: `CreateRepositoryRequest{Name, Private, AutoInit=false}` +
  `NewCreateRepositoryRequest(PublicationRequest)`.
- `webservice/dto/error_response.go`: `ErrorResponse{Message, Errors[]{Message, Code, Field}}` +
  `IsNameTaken() bool` (an error with code `already_exists`, or field `name` whose message contains "already exists").
- `entrypoint/dto/generate_request.go`: new fields `Git bool \`json:"git"\``, `GitHub string \`json:"github"\``,
  `Visibility string \`json:"visibility"\``. New method `WithPublication(git bool, github, visibility string)
  GenerateRequest` (the positional `NewGenerateRequest` stays unchanged for other callers, e.g. the MCP entrypoint),
  and `ToPublicationEntity() entity.PublicationRequest`.
- `entrypoint/dto/generate_response.go`: new fields `Git *GitResult \`json:"git,omitempty"\``,
  `GitHub *GitHubResult \`json:"github,omitempty"\``, built in `NewGenerateResponse` through `NewGitResult` /
  `NewGitHubResult` (nil when not requested).
- `entrypoint/dto/git_result.go`: `GitResult{Branch \`json:"branch"\`, Commit \`json:"commit,omitempty"\`}`.
- `entrypoint/dto/github_result.go`: `GitHubResult{Repository, Visibility, URL, Pushed}` (json `repository`,
  `visibility`, `url`, `pushed`).
- `entrypoint/enums/errorclass/value.go`: `Remote = "remote"` for `http.StatusBadGateway`.

## Packages

- `pkg/errs/remote_error.go`: `RemoteError(err error, description, code string, details ...ErrorDetails) BaseError`,
  status 502, `Unwrap()`.
- `pkg/errs/detailed_error.go`: `WithDetails(err BaseError, details ...ErrorDetails) BaseError`, which keeps code,
  status and description and appends details; `AsBaseError(err, code, description) BaseError` returns `err` when it
  is already coded, else an internal error with the caller's code.

## State transitions of one `new` run with `--github`

```
validated → preflighted (account, name free) → rendered ─┬─ dry run → result (planned)
                                                         └─ written → committed → created → pushed → result
failure after written:   restore target                        → error (remote)
failure after created:   delete repo (deleted|failed) + restore → error (remote, + remoteCleanup detail)
```
