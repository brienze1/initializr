# Contract: `initializr new` remote flags (schemaVersion "1", additive)

Extends `specs/INIT-001-go-generator-cli/contracts/cli.md`. Without `--git` or `--github` nothing changes.

## Flags

| Flag | Value | Default | Notes |
|---|---|---|---|
| `--git` | bool | false | `git init` on `main` + one commit of exactly the generated files |
| `--github` | `owner/name` | — | implies `--git`; creates the repo and pushes `main` |
| `--visibility` | `private` \| `public` | `private` | only valid with `--github` |

## Environment

| Variable | Use |
|---|---|
| `GH_TOKEN`, then `GITHUB_TOKEN` | GitHub token (required with `--github`, dry run included). Never written or printed. |
| `INITIALIZR_GITHUB_API_URL` | API base URL, default `https://api.github.com` (the BDD fake uses this) |

## Exit codes (one row added)

| Code | Class | When |
|---|---|---|
| 5 | `remote` | token rejected; GitHub unreachable, timeout or unexpected answer; create, push or commit failed |

Existing classes gain these cases: `invalid_input` (2) for an invalid `--github` or `--visibility`, `--visibility`
without `--github`, or a missing token; `target_conflict` (3) for a target already containing `.git` (field `git`)
or an existing GitHub repo (field `github`).

## Success (`-o json`)

```json
{
  "schemaVersion": "1",
  "command": "new",
  "result": {
    "targetDir": "/abs/orders",
    "language": "go",
    "entrypoint": "api",
    "integrations": [],
    "options": {"auth": "jwt", "server": "fiber"},
    "created": ["…"],
    "overwritten": [],
    "dryRun": false,
    "git": {"branch": "main", "commit": "2ce258a7b6b08735c6927a9e86775b965369dc4c"},
    "github": {
      "repository": "acme/orders",
      "visibility": "private",
      "url": "https://github.com/acme/orders",
      "pushed": true
    }
  }
}
```

- `git` is present only with `--git`/`--github`; `commit` is omitted in a dry run.
- `github` is present only with `--github`; in a dry run `url` is `https://github.com/<owner>/<name>` and `pushed`
  is `false`; otherwise `url` is GitHub's `html_url`.

Text mode appends `Committed <sha7> on main` and `Pushed to <url>`. Dry run appends `Would commit on main` and
`Would create <visibility> repository <owner>/<name>`.

## Errors (`-o json`, stderr)

```json
{
  "schemaVersion": "1",
  "command": "new",
  "error": {
    "code": "INIT-45502",
    "class": "remote",
    "message": "failed to push main to acme/orders",
    "field": "github",
    "details": [
      {"field": "github", "message": "push failed"},
      {"field": "dir", "message": "rolled back"},
      {"field": "remoteCleanup", "message": "deleted acme/orders"}
    ]
  }
}
```

Codes are listed in `research.md` R6. A failure after the write always carries a `dir: rolled back` detail. A failure
after the repo was created also carries `remoteCleanup: deleted <repo>` or `remoteCleanup: failed: delete <repo> by
hand`. Error messages never contain the token.

## GitHub API calls (what the fake must answer)

| Step | Request | Expected | Other answers |
|---|---|---|---|
| account | `GET /user` | 200 `{"login": …}` | 401 → INIT-40502; other → INIT-41502 |
| availability | `GET /repos/{owner}/{name}` | 404 | 200 → INIT-41409; 401 → INIT-40502; other → INIT-42502 |
| create (owner = login) | `POST /user/repos` `{"name","private","auto_init":false}` | 201 repository | 422 name taken → INIT-42409; 401 → INIT-40502; other → INIT-43502 |
| create (organization) | `POST /orgs/{owner}/repos` (same body) | 201 repository | same |
| cleanup | `DELETE /repos/{owner}/{name}` | 204 | anything else → `remoteCleanup: failed …` |

Every request sends `Authorization: Bearer <token>`, `Accept: application/vnd.github+json`,
`X-GitHub-Api-Version: 2022-11-28` and `User-Agent: initializr`. A dry run sends only the two `GET`s.

## MCP `new` tool

The MCP `new` tool (INIT-005) takes the same three inputs as top-level arguments — `git` (boolean), `github`
(string `owner/name`) and `visibility` (string) — with the same validation, results (`result.git`,
`result.github`) and error codes. The server process reads the token from its own `GH_TOKEN` / `GITHUB_TOKEN`; it is
never an argument.
