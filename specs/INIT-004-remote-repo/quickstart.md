# Quickstart: validating INIT-004

Prerequisites: `make setup`. The `git` binary must be on `PATH`, because the BDD fake remote is a local bare repo.

## Automated

```bash
make bdd TAG=@remote        # every INIT-004 scenario (fake GitHub API + local bare remote)
make bdd-fast               # full non-gate suite: existing behaviour unchanged
make validate               # lint, vet, dead code, vulncheck, tests, coverage
make gate-full              # the generated-repo gates, unchanged by this feature
```

What the `@remote` scenarios prove (see `plan.md` → BDD map):
- `--git` produces one commit on `main` whose files equal `result.created`.
- `--github` creates the repo with the right owner endpoint and visibility, and pushes `main` to the bare remote at
  `result.git.commit`.
- The token value appears in no output, no generated file and no `.git/config`.
- Every failure has the documented exit code and class, and leaves the target as it was. A failure after the
  create also deletes the repo, or reports that it couldn't.
- A dry run sends only `GET`s and writes nothing.

## Manual (optional, real GitHub, your own account)

```bash
export GH_TOKEN=<a token with repo scope>     # never paste it into files
initializr new go --name scratch-init004 --module github.com/<you>/scratch-init004 \
  --github <you>/scratch-init004 --visibility private --dry-run -o json   # preflight only
initializr new go --name scratch-init004 --module github.com/<you>/scratch-init004 \
  --github <you>/scratch-init004 --visibility private -o json
git -C scratch-init004 remote get-url origin   # https URL without credentials
gh repo delete <you>/scratch-init004 --yes     # clean up
```

Expected: exit 0, `result.github.pushed: true`, and the repo on GitHub shows one commit on `main`.
