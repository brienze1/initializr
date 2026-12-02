# Feature Specification: Remote repo creation — git init, GitHub repo, initial push

**Feature Branch**: `init-004`

**Created**: 2026-12-02

**Status**: Draft

**Input**: GitHub issue #14 — "INIT-004 Remote repo creation: git init, GitHub repo, initial push". Let
`initializr new` create the remote GitHub repo and push the initial commit, non-interactively, so an agent can go from
nothing to a pushed repo in one command.

## Clarifications

### Session 2026-12-02

- Q: When the git or GitHub step fails after local generation, what is rolled back? → A: All-or-nothing: remove
  everything this run created locally (`.git` included); if this run created the GitHub repository, attempt to
  delete it; the error reports whether that remote cleanup worked.
- Q: Which error class and exit code do GitHub/git failures use? → A: A new class `remote` with exit code 5; a missing
  token stays `invalid_input` (2) and an existing repository stays `target_conflict` (3).
- Q: What does `--dry-run` do with `--github`? → A: A read-only preflight: requires the token, identifies its user and
  checks the repository does not exist; nothing is created.
- Q: How long may a GitHub call take, and is it retried? → A (settled from the existing contract, no network
  behaviour existed before): each GitHub API call times out after 30 seconds and is never retried; a timeout is a
  `remote` failure (exit 5) and triggers the normal rollback. Rate-limit answers (403/429) are `remote` failures too.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Generate straight into a local git repository (Priority: P1)

An agent (or a human) runs `initializr new go … --git` and gets a generated directory that is already a git
repository on branch `main`, holding exactly one commit that contains every generated file. The JSON result tells
the agent the branch and the commit id, so it can start working (or push elsewhere) without running any git setup.

**Why this priority**: The local commit is the prerequisite for every remote step and is useful on its own (agents can
diff their own work against the generated baseline). It needs no network and no credentials.

**Independent Test**: Run `new … --git -o json` into an empty scenario directory; check that the directory is a git
repository on `main` with one commit whose tree lists exactly the files in `result.created`, and that
`result.git.commit` equals that commit's id.

**Acceptance Scenarios**:

1. **Given** an empty target, **When** the user runs `new go --name orders --module github.com/acme/orders --git -o json`,
   **Then** the exit code is 0, `result.git.branch` is `main`, `result.git.commit` is a 40-hex commit id, the target
   is a git repository whose `main` points at that commit, and the commit contains every path in `result.created`
   and nothing else.
2. **Given** the same command without `--git`, **When** it runs, **Then** no `.git` directory is created and the
   result has no `git` or `github` object (today's behaviour is unchanged).
3. **Given** a target that already contains a `.git` directory and `--force`, **When** the user runs `new … --git`,
   **Then** the command fails with class `target_conflict` (exit 3, field `git`) and the target is unchanged.

---

### User Story 2 - Create the GitHub repository and push `main` in one command (Priority: P1)

An agent runs `initializr new go … --github acme/orders --visibility private` with `GH_TOKEN` (or `GITHUB_TOKEN`) set
in its environment. initializr generates the project, makes the initial commit, creates `acme/orders` on GitHub
(under the token's user, or under the organization `acme` when that differs from the user) with the requested
visibility, and pushes `main`. The JSON result carries the repository full name, visibility, web URL, branch and
commit id.

**Why this priority**: This is the issue's headline outcome: nothing to a pushed repository in one command.

**Independent Test**: With the fake GitHub API and a local bare remote, run `new … --github acme/orders
--visibility public -o json`; check that the fake recorded one repository creation with the right owner, name and
visibility, that the bare remote's `main` equals `result.git.commit`, and that the token appears in no output, no
file in the target and no git config.

**Acceptance Scenarios**:

1. **Given** a valid token for user `acme` and no repo `acme/orders`, **When** the user runs
   `new go --name orders --module github.com/acme/orders --github acme/orders --visibility private -o json`,
   **Then** the exit code is 0, `result.github.repository` is `acme/orders`, `result.github.visibility` is
   `private`, `result.github.url` is the repository's web URL, `result.github.pushed` is `true`, and the remote
   `main` branch is at `result.git.commit`.
2. **Given** the token's user is `alice` and the owner is the organization `acme`, **When** the same command runs,
   **Then** the repository is created under the organization `acme`.
3. **Given** `--github` without `--git`, **When** the command runs, **Then** git is initialized and committed anyway
   (`--github` implies `--git`).
4. **Given** `--github` without `--visibility`, **When** the command runs, **Then** the repository is created
   `private`.
5. **Given** a successful run, **When** the target's git configuration, every generated file, stdout and stderr
   are searched for the token value, **Then** it is found nowhere, and the configured `origin` URL carries no
   credentials.

---

### User Story 3 - Clear, typed failures and an all-or-nothing rollback (Priority: P1)

When anything about the remote request is wrong or fails, the agent gets one structured error with a stable code,
class and exit code, and the machine is left exactly as it was: no half-generated directory, no stray `.git`, and,
when this run created the GitHub repository before failing, an attempt to delete it, with the error saying whether
that cleanup worked. Re-running the same command after fixing the cause is always safe.

**Why this priority**: Agents cannot recover from ambiguous partial states; the existing contract already promises
"a failed generation leaves the target as it was found".

**Independent Test**: Drive each failure through the fake GitHub API (missing token, rejected token, existing repo,
create failure, push failure) and check the exit code, the error class and code, and that the target and the fake
remote are back to their starting state.

**Acceptance Scenarios**:

1. **Given** `--github` and neither `GH_TOKEN` nor `GITHUB_TOKEN` set, **When** the command runs, **Then** it fails
   with `invalid_input` (exit 2, field `github`) before writing anything.
2. **Given** a token the API rejects (HTTP 401), **When** the command runs, **Then** it fails with class `remote`
   (exit 5, field `github`) before writing anything.
3. **Given** `acme/orders` already exists, **When** the command runs, **Then** it fails with `target_conflict`
   (exit 3, field `github`) before writing anything.
4. **Given** an invalid `--github` value (`acme`, `acme/`, `/orders`, `a/b/c`, `-acme/orders`, `acme/..`), or
   `--visibility` other than `private`/`public`, or `--visibility` without `--github`, **When** the command runs,
   **Then** it fails with `invalid_input` (exit 2, field `github` or `visibility`) and nothing is written.
5. **Given** the repository creation call fails after the files were written and committed, **When** the command
   runs, **Then** it fails with class `remote` (exit 5) and the target is restored: generated files, generated
   directories and `.git` removed; pre-existing files untouched.
6. **Given** the push fails after the repository was created, **When** the command runs, **Then** it fails with
   class `remote` (exit 5), the target is restored, the created repository is deleted, and the error details report
   the remote cleanup as `deleted`; when the delete call itself fails, the details report it as `failed` and name the
   repository to delete by hand.

---

### User Story 4 - Dry run previews the remote step with a read-only preflight (Priority: P2)

An agent runs the full command with `--dry-run` and learns exactly what would happen (files, repository, visibility,
URL, branch) and whether the real run would succeed on the remote side (token accepted, repository name free),
without writing, committing, creating or pushing anything.

**Why this priority**: The contract requires every writing command to offer a dry run; a preflight makes the preview
trustworthy for agents planning a run.

**Independent Test**: Run with `--dry-run --github acme/orders`; check the result's `github` object, that the fake
received only read requests, and that nothing exists on disk.

**Acceptance Scenarios**:

1. **Given** a valid token and a free name, **When** the user runs `new … --github acme/orders --dry-run -o json`,
   **Then** the exit code is 0, `result.dryRun` is `true`, `result.git.branch` is `main`, `result.git.commit` is
   absent, `result.github.repository/visibility/url` are reported, `result.github.pushed` is `false`, the fake
   GitHub API received no write request, and the target does not exist.
2. **Given** `--dry-run --github` with no token, a rejected token or an existing repo, **When** it runs, **Then** it
   fails exactly as the real run would (exit 2, 5 and 3 respectively).
3. **Given** `--dry-run --git` without `--github`, **When** it runs, **Then** it succeeds offline with
   `result.git.branch` = `main` and no `.git` created.

### Edge Cases

- `--github` owner differs only in letter case from the token's login: treated as the user's own account (GitHub
  logins are case-insensitive).
- Target already a git repository (`.git` present) with `--git` or `--github`: `target_conflict`, field `git`; with
  neither flag, today's `--force` behaviour is unchanged.
- `--force` into a directory with pre-existing files plus `--git`: the initial commit contains only the generated
  files; pre-existing untracked files stay untracked and are never deleted by a rollback. Files that `--force`
  overwrote cannot be restored by a rollback; the error lists them under `overwritten`, as the existing write
  rollback does.
- GitHub API unreachable (connection refused, timeout) or answering 5xx: class `remote`, exit 5.
- Token lacks the permission to create the repository (403 on create) or to delete it during cleanup: the create
  failure is `remote`; a failed cleanup is reported in the error details, never hidden.
- Both `GH_TOKEN` and `GITHUB_TOKEN` set: `GH_TOKEN` wins (same precedence as the GitHub CLI). A variable set to an
  empty or whitespace-only value counts as unset; both unset/empty with `--github` is the missing-token error.
- The push URL GitHub returns is not `https://`: the token is never attached to it (it is sent only over HTTPS and
  only as an in-memory credential); a plain local path (the BDD fake remote) is pushed without credentials.
- Text output mode: success prints the repository URL and commit after the file count; errors keep the one-line
  `error [<code>] <message> (field: <field>)` format.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: `new` MUST accept an opt-in `--git` flag that, after the files are written, makes the target a git
  repository on branch `main` with exactly one commit containing exactly the generated files.
- **FR-002**: `new` MUST accept an opt-in `--github <owner>/<name>` flag that implies `--git`, creates that repository
  on GitHub and pushes `main` to it; the remote is registered as `origin` with a credential-free HTTPS URL.
- **FR-003**: `new` MUST accept `--visibility private|public` (default `private`), valid only together with
  `--github`.
- **FR-004**: `--github` MUST be validated before anything is written: exactly one `/`; owner 1–39 characters of
  letters, digits and single inner dashes, not starting or ending with a dash; name 1–100 characters of letters,
  digits, `.`, `-`, `_`, and not `.` or `..`. Violations are `invalid_input` on field `github`.
- **FR-005**: The GitHub token MUST be read only from `GH_TOKEN`, then `GITHUB_TOKEN`; it MUST never be written to
  disk (generated files, git config, remote URL), logs, stdout, stderr or test fixtures.
- **FR-006**: Before writing anything, a `--github` run MUST preflight GitHub with read-only calls: identify the
  token's user (401 → `remote`), and check that `<owner>/<name>` does not exist (exists → `target_conflict`).
- **FR-007**: The repository MUST be created under the token's user when the owner equals that user's login
  (case-insensitive), otherwise under the organization named by the owner, with the requested visibility.
- **FR-008**: A missing token with `--github` MUST fail as `invalid_input` (exit 2, field `github`).
- **FR-009**: GitHub and git failures (rejected token, API error or unreachable API, create failure, push failure,
  local commit failure) MUST fail with a new error class `remote` and exit code 5, each with its own error code.
- **FR-010**: A target that already contains `.git` MUST fail `--git`/`--github` runs with `target_conflict`
  (exit 3, field `git`) before writing anything.
- **FR-011**: When a step after the file write fails (commit, create, push), the run MUST roll back everything it
  created locally (files, directories, `.git`, and the target directory itself when it did not exist before), keep
  every pre-existing file, and, when this run created the GitHub repository, attempt to delete it. The error details
  MUST report the remote cleanup outcome (`deleted` or `failed` plus the repository name) when a repository was
  created.
- **FR-012**: The JSON success result MUST gain, only when requested, a `git` object (`branch`, and `commit` when
  a commit was made) and a `github` object (`repository`, `visibility`, `url`, `pushed`); runs without the flags MUST
  produce exactly today's result. Adding these fields keeps `schemaVersion` "1".
- **FR-013**: `--dry-run` with `--github` MUST run the same validation and read-only preflight, require the token,
  report the `git` and `github` objects (no commit, `pushed: false`), and MUST NOT write, commit, create or push.
  `--dry-run` with only `--git` stays offline.
- **FR-014**: The GitHub API base URL MUST default to `https://api.github.com` and be overridable through the
  `INITIALIZR_GITHUB_API_URL` environment variable (used by the BDD suite's fake API).
- **FR-015**: The initial commit's author MUST be the user's global git identity when one is configured, otherwise
  `initializr <initializr@users.noreply.github.com>`; the commit message is `Initial commit from initializr`.
- **FR-016**: The text-mode success output MUST add `Committed <short sha> on main` for `--git` and
  `Pushed to <url>` for `--github` (dry run: `Would commit on main` and `Would create <visibility> repository
  <owner>/<name>`).
- **FR-017**: Each GitHub API call MUST time out after 30 seconds and MUST NOT be retried; timeouts, unreachable API,
  and every unexpected status (401, 403 incl. rate limiting, 429, 5xx, a 422 other than "name already exists") are
  `remote` failures. The only statuses mapped elsewhere are: 404 on the existence check (= name is free) and
  200 on the existence check or 422 "name already exists" on create (= `target_conflict`).

### Key Entities

- **Publication request**: what the user asked for beyond the files: whether to commit locally, the GitHub repository
  (owner, name), and its visibility. Validated on its own, independent of the generation request.
- **Repository name**: an `owner/name` pair with GitHub's naming rules and the case-insensitive ownership check.
- **Publication result**: branch, commit id, repository full name, visibility, URL and whether the push happened.
- **Remote cleanup outcome**: whether a repository created by a failed run was deleted, reported in the error.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: One command takes an agent from an empty directory to a pushed GitHub repository, with zero prompts and
  zero follow-up commands.
- **SC-002**: In 100% of the failure scenarios (missing or rejected token, existing repo, invalid name, create
  failure, push failure), the target directory afterwards is byte-for-byte what it was before the run.
- **SC-003**: The token value appears in 0 places across stdout, stderr, the generated files and the git
  configuration in every scenario of the suite.
- **SC-004**: Every failure maps to exactly one documented exit code (2, 3, 4, 5 or 1), so an agent can branch on
  the exit code alone.
- **SC-005**: Runs without `--git`/`--github` produce output identical to today's (the existing suite and golden
  files stay green unchanged).

## Assumptions

- The default branch name is `main`; customizing it is out of scope.
- Only GitHub.com and GitHub-compatible API URLs are supported; GitLab, Bitbucket and branch protection are out of
  scope (issue).
- Seeding issue labels in the generated repository is skipped: the issue marks it optional, and it adds a fourth
  remote write with its own rollback path for no generation-time benefit. It can be its own task later.
- Tests never touch real GitHub: the BDD suite runs the real binary against a fake GitHub API (selected by
  `INITIALIZR_GITHUB_API_URL`) whose clone URL points at a local bare repository.
- `INITIALIZR_GITHUB_API_URL` is a testing / GitHub-compatible-server hook: the token is sent to whatever base URL it
  names, so it is only honoured from the environment of the person running the command (never from files or flags).
- An interrupted run (SIGINT/SIGKILL mid-push) gets no rollback: initializr installs no signal handlers today, and a
  half-finished run is cleaned up by re-running after deleting the target and, if created, the repository.
- Rollback cannot restore files that `--force` overwrote (same limit as today's write rollback); such files are
  listed in the error.
