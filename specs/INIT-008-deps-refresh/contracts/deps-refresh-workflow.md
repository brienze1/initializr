# Contract: `.github/workflows/deps-refresh.yml`

- **Triggers**: `schedule: cron "0 6 * * 1"` and `workflow_dispatch`.
- **Permissions** (workflow level, exactly): `contents: write`, `pull-requests: write`, `actions: write`.
- **Concurrency**: group `deps-refresh`, `cancel-in-progress: false`.
- **Job `refresh`** (`ubuntu-latest`, `timeout-minutes: 120`), steps in order:
  1. `actions/checkout@v4` (ref `main`), `actions/setup-go@v5` (`go-version-file: go.mod`), `make setup`.
  2. `make templates-refresh REFRESH_REPORT=$RUNNER_TEMP/refresh.md`. On failure the job fails and nothing is
     pushed.
  3. If `git status --porcelain -- templates/go` is empty, print `nothing to refresh` and stop with success.
  3b. `git fetch origin deps/template-refresh` (a missing branch is fine). If it exists and `git diff --quiet origin/deps/template-refresh -- templates/go`
     holds after the commit below, skip the push and step 7, and only refresh the PR body (spec edge case "Nothing
     new since the open refresh PR").
  4. Commit only `templates/go` as `github-actions[bot]` with message `chore(deps): refresh template lockfiles`,
     on branch `deps/template-refresh` (`git checkout -B`), then `git push --force origin deps/template-refresh`.
  5. PR body = report + the note: *"Opened by the deps-refresh workflow. Pull requests created with `GITHUB_TOKEN`
     don't trigger CI, so this workflow dispatched `ci.yml` on `deps/template-refresh`. The required `validate` and
     `gate-full` checks on this PR come from that run. Not auto-merged. The branch is rebuilt from `main` and
     force-pushed on every refresh, so don't push fixes to it."*
  6. If an open PR exists (`gh pr list --head deps/template-refresh --base main --state open`), run
     `gh pr edit <n> --body-file`. Otherwise run
     `gh pr create --base main --head deps/template-refresh --title "chore(deps): refresh template lockfiles"`, and
     remember whether it failed.
  7. `gh workflow run ci.yml --ref deps/template-refresh`, always after a push.
  8. If step 6 failed: `::error::` with *"Refresh pushed to deps/template-refresh, but GitHub refused to open the pull
     request. Open it by hand
     (https://github.com/<repo>/compare/main...deps/template-refresh) or enable Settings → Actions → General →
     'Allow GitHub Actions to create and approve pull requests'."* Then `exit 1`.
- **Never**: `gh pr merge`, `--auto`, or edits under `.github/`.
- `gh` authenticates through `GH_TOKEN: ${{ github.token }}`.

`ci.yml` change: `on:` gains `workflow_dispatch:`. Nothing else changes.
