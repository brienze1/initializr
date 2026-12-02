#language: en
#utf-8

@all @maintenance @dependency_refresh
Feature: Template lockfiles are refreshed on a schedule

  @dependency_refresh_seeds
  Scenario: Every seed version in the base go.mod template is the version the lockfiles ship
    Then the requires in the file "{{repo}}/templates/go/base/go.mod.tmpl" should all have the highest version of their module among the files matching "{{repo}}/templates/go/modules/*/go.mod.lock"

  @dependency_refresh_seeds_behind
  Scenario: A seed older than its locked version is reported
    Given the file "seeds/go.mod.tmpl" exists with content
      """
      module [[.Module]]

      go 1.26.0

      require (
          example.com/kept v1.2.0
          example.com/stale v1.0.0
      [[- if has "redis"]]
          example.com/unlocked v0.1.0
      [[- end]]
      )
      """
    And the file "locks/base/go.mod.lock" exists with content
      """
      module example.com/lockfile

      go 1.26.0

      require (
          example.com/kept v1.2.0
          example.com/stale v1.0.0
      )
      """
    And the file "locks/base+redis/go.mod.lock" exists with content
      """
      module example.com/lockfile

      go 1.26.0

      require (
          example.com/kept v1.1.0
          example.com/stale v1.3.0
      )
      """
    Then the requires in the file "seeds/go.mod.tmpl" should not all have the highest version of their module among the files matching "locks/*/go.mod.lock"

  @dependency_refresh_seeds_current
  Scenario: Seeds equal to their highest locked version pass, and modules no lockfile knows are ignored
    Given the file "seeds/go.mod.tmpl" exists with content
      """
      module [[.Module]]

      require (
          example.com/kept v1.2.0
          example.com/unlocked v0.1.0
      )
      """
    And the file "locks/base/go.mod.lock" exists with content
      """
      module example.com/lockfile

      require example.com/kept v1.2.0
      """
    And the file "locks/base+redis/go.mod.lock" exists with content
      """
      module example.com/lockfile

      require example.com/kept v1.1.0
      """
    Then the requires in the file "seeds/go.mod.tmpl" should all have the highest version of their module among the files matching "locks/*/go.mod.lock"

  @dependency_refresh_make
  Scenario: The Makefile offers a local dependency refresh in upgrade mode with the vulnerability scan
    Then the file "{{repo}}/Makefile" should contain "templates-refresh:"
    And the file "{{repo}}/Makefile" should contain "go run ./scripts/lockfiles -upgrade -govulncheck $(GOBIN_DIR)/govulncheck"
    And the file "{{repo}}/Makefile" should contain "REFRESH_REPORT ?="

  @dependency_refresh_make_scope
  Scenario: The ordinary lockfile target stays a plain run, without upgrade or scan
    Then the file "{{repo}}/Makefile" should contain "templates-gomod:"
    And the file "{{repo}}/Makefile" should contain "	go run ./scripts/lockfiles"
    And the file "{{repo}}/Makefile" should not contain "go run ./scripts/lockfiles -govulncheck"

  @dependency_refresh_workflow_triggers
  Scenario: The refresh workflow runs weekly and on demand with exactly the three write permissions
    Then the file "{{repo}}/.github/workflows/deps-refresh.yml" should exist
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "0 6 * * 1"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "workflow_dispatch:"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "contents: write"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "pull-requests: write"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "actions: write"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should not contain "id-token"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should not contain "secrets."
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "make templates-refresh"

  @dependency_refresh_workflow_pr
  Scenario: The refresh workflow pushes one branch, keeps one pull request and dispatches CI on it
    Then the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "git push --force origin deps/template-refresh"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "gh pr list --head deps/template-refresh --base main --state open"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "gh pr edit"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "gh pr create --base main --head deps/template-refresh"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "gh workflow run ci.yml --ref deps/template-refresh"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "nothing to refresh"

  @dependency_refresh_workflow_refused
  Scenario: The refresh workflow fails loudly when GitHub refuses to open the pull request
    Then the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "::error::"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "Allow GitHub Actions to create and approve pull requests"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "compare/main...deps/template-refresh"

  @dependency_refresh_workflow_scope
  Scenario: The refresh workflow never merges and only commits the template tree
    Then the file "{{repo}}/.github/workflows/deps-refresh.yml" should contain "git add templates/go"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should not contain "gh pr merge"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should not contain "--auto"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should not contain "git add -A"
    And the file "{{repo}}/.github/workflows/deps-refresh.yml" should not contain "git add ."

  @dependency_refresh_ci_dispatch
  Scenario: CI can be dispatched on a branch and keeps its read-only token
    Then the file "{{repo}}/.github/workflows/ci.yml" should contain "workflow_dispatch:"
    And the file "{{repo}}/.github/workflows/ci.yml" should contain "contents: read"
    And the file "{{repo}}/.github/workflows/ci.yml" should not contain "actions: write"

  @dependency_refresh_docs
  Scenario: The contributor guide documents the refresh
    Then the file "{{repo}}/CLAUDE.md" should contain "make templates-refresh"
    And the file "{{repo}}/CLAUDE.md" should contain "deps-refresh"
