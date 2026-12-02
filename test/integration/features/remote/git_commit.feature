#language: en
#utf-8

@all @agent @remote @git_commit
Feature: Generate straight into a local git repository

  @git_commit_creates
  Scenario: --git makes the target a repository on main with one commit of exactly the generated files
    When I run initializr with args "new go --name orders --module github.com/acme/orders --git -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.git.branch" should be "main"
    And the stdout JSON field "result.git.commit" should exist
    And the stdout JSON field "result.github" should not exist
    And I save the stdout JSON field "result.git.commit" as "commit"
    And I save the stdout JSON field "result.created" as "created"
    When I run "git rev-parse main" in "orders"
    Then the stdout should contain the saved "commit"
    And the stdout should match "^[0-9a-f]{40}\s*$"
    When I run "git symbolic-ref HEAD" in "orders"
    Then the stdout should contain "refs/heads/main"
    When I run "git rev-list --count main" in "orders"
    Then the stdout should match "^1\s*$"
    When I run "git ls-tree -r --name-only main" in "orders"
    Then the stdout lines should equal the saved "created"
    When I run "git status --porcelain" in "orders"
    Then the stdout should be empty

  @git_commit_default_identity
  Scenario: Without a global git identity the commit is authored by initializr
    Given the "HOME" env var is set to "{{root}}/home"
    And the "XDG_CONFIG_HOME" env var is set to "{{root}}/home/.config"
    And an empty directory "home"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --git -o json"
    Then the exit code should be 0
    When I run "git log -1 --format='%an <%ae>|%s'" in "orders"
    Then the stdout should contain "initializr <initializr@users.noreply.github.com>|Initial commit from initializr"

  @git_commit_global_identity
  Scenario: The user's global git identity authors the commit
    Given the "HOME" env var is set to "{{root}}/home"
    And the "XDG_CONFIG_HOME" env var is set to "{{root}}/home/.config"
    And the file "home/.gitconfig" exists with content
      """
      [user]
      	name = Ada Lovelace
      	email = ada@example.com
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --git -o json"
    Then the exit code should be 0
    When I run "git log -1 --format='%an <%ae>|%s'" in "orders"
    Then the stdout should contain "Ada Lovelace <ada@example.com>|Initial commit from initializr"

  @git_commit_scope_guard
  Scenario: Without --git nothing about git changes
    When I run initializr with args "new go --name orders --module github.com/acme/orders -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.git" should not exist
    And the stdout JSON field "result.github" should not exist
    And the path "orders/.git" should not exist

  @git_commit_force_untracked
  Scenario: Pre-existing files stay untracked and only generated files are committed
    Given the file "target/notes.txt" exists with content
      """
      keep me
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir target --force --git -o json"
    Then the exit code should be 0
    And I save the stdout JSON field "result.created" as "created"
    And the file "target/notes.txt" should contain "keep me"
    When I run "git ls-tree -r --name-only main" in "target"
    Then the stdout lines should equal the saved "created"
    When I run "git status --porcelain" in "target"
    Then the stdout should contain "?? notes.txt"

  @git_commit_existing_repository
  Scenario: A target that is already a git repository is a conflict and stays unchanged
    Given the file "target/.git/HEAD" exists with content
      """
      ref: refs/heads/main
      """
    And the file "target/notes.txt" exists with content
      """
      keep me
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir target --force --git -o json"
    Then the exit code should be 3
    And the stdout should be empty
    And the stderr JSON field "error.class" should be "target_conflict"
    And the stderr JSON field "error.code" should be "INIT-40409"
    And the stderr JSON field "error.field" should be "git"
    And the directory "target" should contain only the files
      """
      .git/HEAD
      notes.txt
      """

  @git_commit_text
  Scenario: Text output reports the commit
    When I run initializr with args "new go --name orders --module github.com/acme/orders --git"
    Then the exit code should be 0
    And the stdout should match "Committed [0-9a-f]{7} on main"
