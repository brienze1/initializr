#language: en
#utf-8

@all @workspace
Feature: Generated repositories ship a ready-to-use AI workspace

  @workspace_core_skills
  Scenario Outline: The Go core skill <skill> is always present
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/<skill>" should exist

    Examples:
      | skill                 |
      | architecture.md       |
      | naming-conventions.md |
      | comments.md           |
      | entities.md           |
      | enums.md              |
      | usecases.md           |
      | services.md           |
      | adapters.md           |
      | properties.md         |
      | dependency-injection.md |
      | makefile.md           |
      | bdd-testing.md        |
      | bdd-feature-files.md  |
      | bdd-step-definitions.md |
      | testing-setup.md      |
      | unit-testing.md       |
      | mock-generic.md       |
      | pkg-generic.md        |
      | pkg-errs.md           |
      | pkg-logger.md         |
      | github-issues.md      |
      | speckit-specify/SKILL.md |
      | speckit-plan/SKILL.md |
      | speckit-implement/SKILL.md |

  @workspace_commands
  Scenario Outline: The task-flow command <command> is present
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/commands/<command>.md" should exist

    Examples:
      | command        |
      | research-task  |
      | spec-task      |
      | create-tests   |
      | implement-task |
      | refactor-diff  |

  @workspace_spec_kit
  Scenario: Spec Kit is initialised with an empty specs folder
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.specify/memory/constitution.md" should exist
    And the file "out/.specify/templates/spec-template.md" should exist
    And the file "out/.specify/templates/plan-template.md" should exist
    And the file "out/.specify/scripts/bash/create-new-feature.sh" should exist
    And the file "out/.specify/init-options.json" should exist
    And the directory "out/specs" should contain only the files
      """
      .gitkeep
      """

  @workspace_claude_md
  Scenario: CLAUDE.md describes this repository and only its blocks
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres --dir out -o json"
    Then the exit code should be 0
    And the file "out/CLAUDE.md" should contain "orders"
    And the file "out/CLAUDE.md" should contain "github.com/acme/orders"
    And the file "out/CLAUDE.md" should contain "api"
    And the file "out/CLAUDE.md" should contain "postgres"
    And the file "out/CLAUDE.md" should not contain "redis"
    And the file "out/CLAUDE.md" should not contain "sqs"
    And the file "out/CLAUDE.md" should not contain "http-client"
    And the file "out/CLAUDE.md" should contain "## Skills — work in blocks"
    And the file "out/CLAUDE.md" should contain "make validate"
    And the file "out/CLAUDE.md" should contain "make bdd"
    And the file "out/CLAUDE.md" should contain "/implement-task"

  @workspace_references
  Scenario Outline: Every skill and command CLAUDE.md references exists (<with>)
    When I run initializr with args "new go --name orders --module github.com/acme/orders <with> --dir out -o json"
    Then the exit code should be 0
    And every match of "\.claude/skills/([A-Za-z0-9_./-]+\.md)" in the file "out/CLAUDE.md" should exist under "out/.claude/skills"
    And every match of "`/((?:research|spec|implement)-task|create-tests|refactor-diff)`" in the file "out/CLAUDE.md" should exist under "out/.claude/commands" with suffix ".md"

    Examples:
      | with                                   |
      | --entrypoint api                       |
      | --with postgres                        |
      | --with redis,sqs                       |
      | --with postgres,redis,sqs,http-client  |

  @workspace_prefix_and_repo
  Scenario: Commands use the derived issue prefix and GitHub repository
    When I run initializr with args "new go --name orders-api --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/commands/spec-task.md" should contain "ORDERS-"
    And the file "out/.claude/commands/spec-task.md" should contain "--repo acme/orders"
    And the file "out/.claude/skills/github-issues.md" should contain "ORDERS-"
    And the file "out/CLAUDE.md" should contain "ORDERS-"

  @workspace_prefix_fallback
  Scenario: Non-GitHub modules omit --repo and short names fall back to TASK
    When I run initializr with args "new go --name a12 --module example.com/a12 --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/commands/spec-task.md" should contain "TASK-"
    And the file "out/.claude/commands/spec-task.md" should not contain "--repo"
    And the file "out/.claude/commands/implement-task.md" should not contain "--repo"

  @workspace_implement_stops_at_pr
  Scenario: The generated /implement-task opens a pull request and never merges
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/commands/implement-task.md" should contain "gh pr create"
    And the file "out/.claude/commands/implement-task.md" should not contain "gh pr merge"
    And the file "out/.claude/commands/implement-task.md" should not contain "gh pr checks"
    And the file "out/.claude/commands/implement-task.md" should contain "make validate"

  @workspace_readme
  Scenario Outline: README.md has the <section> section
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/README.md" should contain "## <section>"

    Examples:
      | section          |
      | Overview         |
      | Blocks           |
      | Configuration    |
      | Run              |
      | Test             |
      | Validate         |
      | Working with AI  |
