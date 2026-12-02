#language: en
#utf-8

@all @agent @remote @dry_run @github_dry_run
Feature: A dry run previews the remote step with a read-only preflight

  Background:
    Given the "INITIALIZR_GITHUB_API_URL" env var is set to the mocked api url
    And the "GH_TOKEN" env var is set to "fake-gh-token-0000"
    And the "GITHUB_TOKEN" env var is unset
    And the 1 "GET" request to "/user" returns status 200 with the following response
      """
      { "login": "acme" }
      """
    And the 1 "GET" request to "/repos/acme/orders" returns status 404 with the following response
      """
      { "message": "Not Found" }
      """

  @github_dry_run_plan
  Scenario: A dry run reports the repository it would create and writes nothing
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders --dry-run -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.dryRun" should be "true"
    And the stdout JSON field "result.git.branch" should be "main"
    And the stdout JSON field "result.git.commit" should not exist
    And the stdout JSON field "result.github.repository" should be "acme/orders"
    And the stdout JSON field "result.github.visibility" should be "private"
    And the stdout JSON field "result.github.url" should be "https://github.com/acme/orders"
    And the stdout JSON field "result.github.pushed" should be "false"
    And the mocked api should have received 1 "GET" request to "/user"
    And the mocked api should have received 1 "GET" request to "/repos/acme/orders"
    And the mocked api should have received 0 "POST" requests
    And the mocked api should have received 0 "DELETE" requests
    And the path "orders" should not exist

  @github_dry_run_no_token
  Scenario: A dry run needs the token like the real run
    Given the "GH_TOKEN" env var is unset
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders --dry-run -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.code" should be "INIT-41400"
    And the path "orders" should not exist

  @github_dry_run_rejected_token
  Scenario: A dry run fails on a rejected token like the real run
    Given the 1 "GET" request to "/user" returns status 401 with the following response
      """
      { "message": "Bad credentials" }
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders --dry-run -o json"
    Then the exit code should be 5
    And the stderr JSON field "error.code" should be "INIT-40502"
    And the path "orders" should not exist

  @github_dry_run_repository_exists
  Scenario: A dry run fails on an existing repository like the real run
    Given the 1 "GET" request to "/repos/acme/orders" returns status 200 with the following response
      """
      { "full_name": "acme/orders", "html_url": "https://github.com/acme/orders", "private": true }
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders --dry-run -o json"
    Then the exit code should be 3
    And the stderr JSON field "error.code" should be "INIT-41409"
    And the path "orders" should not exist

  @github_dry_run_git_only
  Scenario: A --git dry run stays offline and creates nothing
    When I run initializr with args "new go --name orders --module github.com/acme/orders --git --dry-run -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.git.branch" should be "main"
    And the stdout JSON field "result.git.commit" should not exist
    And the stdout JSON field "result.github" should not exist
    And the mocked api should have received 0 "GET" requests
    And the path "orders" should not exist

  @github_dry_run_text
  Scenario: Text-mode dry run announces the commit and the repository
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders --visibility public --dry-run"
    Then the exit code should be 0
    And the stdout should contain "Would commit on main"
    And the stdout should contain "Would create public repository acme/orders"
    And the path "orders" should not exist
