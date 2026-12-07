#language: en
#utf-8

@all @agent @generate_tidy
Feature: Generated modules are tidied, and generation still succeeds when tidy cannot run

  @generate_tidy_online
  Scenario: An online generation is tidied before the commit and reports no warnings
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo --git -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.warnings" should have 0 items
    When I run "git status --porcelain" in "repo"
    Then the stdout should be empty
    Given I save the content of the file "repo/go.mod" as "go_mod"
    And I save the content of the file "repo/go.sum" as "go_sum"
    When I run "go mod tidy" in "repo"
    Then the exit code should be 0
    And the file "repo/go.mod" should have the saved content "go_mod"
    And the file "repo/go.sum" should have the saved content "go_sum"

  @generate_tidy_online_text
  Scenario: An online text-mode generation prints no warning
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo"
    Then the exit code should be 0
    And the stdout should contain "Created"
    And the stderr should not contain "Warning:"

  @generate_tidy_unavailable
  Scenario Outline: When tidy cannot run (<case>) the repository is still generated from the atom union with one warning
    Given the "<variable>" env var is set to "<value>"
    And the "GOMODCACHE" env var is set to "{{root}}/modcache"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.dryRun" should be "false"
    And the stdout JSON array "result.warnings" should have 1 items
    And the stdout JSON array "result.warnings" should have 1 items where "code" is "INIT-48502"
    And the stdout should contain "go mod tidy did not run in"
    And the stdout should contain "run go mod tidy there once online"
    And the file "repo/go.mod" should contain "module github.com/acme/orders"
    And the file "repo/go.mod" should contain "github.com/gofiber/fiber"
    And the file "repo/go.sum" should exist
    And the file "repo/cmd/server/main.go" should exist

    Examples:
      | case                     | variable | value          |
      | module proxy unreachable | GOPROXY  | off            |
      | Go toolchain missing     | PATH     | {{root}}/nobin |

  @generate_tidy_unavailable_git
  Scenario: When tidy cannot run the initial commit is still created and the warning reported
    Given the "GOPROXY" env var is set to "off"
    And the "GOMODCACHE" env var is set to "{{root}}/modcache"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo --git -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.git.commit" should exist
    And the stdout JSON array "result.warnings" should have 1 items where "code" is "INIT-48502"
    When I run "git status --porcelain" in "repo"
    Then the stdout should be empty

  @generate_tidy_unavailable_text
  Scenario: When tidy cannot run the text summary stays on stdout and the warning goes to stderr
    Given the "GOPROXY" env var is set to "off"
    And the "GOMODCACHE" env var is set to "{{root}}/modcache"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo"
    Then the exit code should be 0
    And the stdout should contain "Created"
    And the stdout should not contain "Warning:"
    And the stderr should contain "Warning: go mod tidy did not run in"
    And the stderr should contain "run go mod tidy there once online"

  @generate_tidy_unavailable_json_stderr
  Scenario: When tidy cannot run in JSON mode nothing is printed on stderr
    Given the "GOPROXY" env var is set to "off"
    And the "GOMODCACHE" env var is set to "{{root}}/modcache"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.warnings" should have 1 items
    And the stderr should be empty

  @generate_tidy_dry_run
  Scenario: A dry run never tidies, writes nothing and reports no warning even offline
    Given the "GOPROXY" env var is set to "off"
    And the "GOMODCACHE" env var is set to "{{root}}/modcache"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo --dry-run -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.dryRun" should be "true"
    And the stdout JSON array "result.warnings" should have 0 items
    And the path "repo" should not exist

  @generate_tidy_no_secrets
  Scenario: A proxy password never reaches the warning
    Given the "GOPROXY" env var is set to "https://user:s3cret@127.0.0.1:1"
    And the "GOMODCACHE" env var is set to "{{root}}/modcache"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.warnings" should have 1 items where "code" is "INIT-48502"
    And the stdout should not contain "s3cret"
    And the stderr should not contain "s3cret"
