# initializr

> Work in progress.

An agentic project initializer: a Go CLI (installed with Homebrew) that humans or AI agents use to generate
ready-to-code repositories — architecture skeleton, BDD suite with a working end-to-end example, `.claude/` skills
and commands, `CLAUDE.md` and `README.md` — and optionally create the GitHub repo and push the first commit.
First target: Go REST APIs. See `docs/research/001-foundations.md`.

## Spec-driven development

This repo uses [GitHub Spec Kit](https://github.com/github/spec-kit) (v0.12.4.dev0, our
customized copy from Xenon) with the Claude integration. Every feature starts as a spec under
`specs/` before any code is written.

```
.specify/            Spec Kit config, templates, scripts and the project constitution
.claude/skills/      speckit-* skills (the slash commands below)
specs/               One folder per feature: spec.md, plan.md, tasks.md, ...
```

### Workflow

| Step | Command                | Output                                    |
|------|------------------------|-------------------------------------------|
| 0    | `/speckit-constitution` | `.specify/memory/constitution.md` (once)  |
| 1    | `/speckit-specify`      | `specs/<ID>-<name>/spec.md`               |
| 2    | `/speckit-clarify`      | Open questions resolved in the spec       |
| 3    | `/speckit-plan`         | `plan.md`, `research.md`, `data-model.md` |
| 4    | `/speckit-tasks`        | `tasks.md`                                |
| 5    | `/speckit-analyze`      | Cross-artifact consistency report         |
| 6    | `/speckit-implement`    | The code                                  |

Also available: `/speckit-checklist`, `/speckit-converge`, `/speckit-taskstoissues`.

### Feature folder naming

Feature folders are prefixed with the task id when one exists (`INIT-008-project-generator`),
taken from the issue title, the arguments or the branch name (`init-008`). Without a task id
they fall back to a sequential number (`001-project-generator`).

## Getting started

_TBD — setup, build and run instructions._
