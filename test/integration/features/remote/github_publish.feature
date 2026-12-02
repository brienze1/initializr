#language: en
#utf-8

@all @agent @remote @github_publish
Feature: Create the GitHub repository and push main in one command

  Background:
    Given the "INITIALIZR_GITHUB_API_URL" env var is set to the mocked api url
    And the "GH_TOKEN" env var is set to "fake-gh-token-0000"
    And the "GITHUB_TOKEN" env var is unset
    And I run "git init --bare remote.git" in "."
    And the 1 "GET" request to "/user" returns status 200 with the following response
      """
      { "login": "acme" }
      """
    And the 1 "GET" request to "/repos/acme/orders" returns status 404 with the following response
      """
      { "message": "Not Found" }
      """
    And the 1 "POST" request to "/user/repos" returns status 201 with the following response
      """
      {
        "full_name": "acme/orders",
        "html_url": "https://github.com/acme/orders",
        "clone_url": "{{root}}/remote.git",
        "private": true
      }
      """

  @github_publish_user
  Scenario: The repository is created under the token's user and main is pushed
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders --visibility private -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.github.repository" should be "acme/orders"
    And the stdout JSON field "result.github.visibility" should be "private"
    And the stdout JSON field "result.github.url" should be "https://github.com/acme/orders"
    And the stdout JSON field "result.github.pushed" should be "true"
    And the stdout JSON field "result.git.branch" should be "main"
    And the mocked api should have received 1 "POST" request to "/user/repos"
    And the mocked api should have received 0 "POST" requests to "/orgs/acme/repos"
    And the 1 "POST" request for "/user/repos" json body should have the variable "name" with value "orders"
    And the 1 "POST" request for "/user/repos" json body should have the variable "private" with value "true"
    And the 1 "POST" request for "/user/repos" headers should have the variable "Authorization" with value "Bearer fake-gh-token-0000"
    And the directory "orders/.git" should exist
    And I save the stdout JSON field "result.git.commit" as "commit"
    When I run "git --git-dir=remote.git rev-parse main" in "."
    Then the stdout should contain the saved "commit"

  @github_publish_org
  Scenario: An owner other than the token's user creates the repository in that organization
    Given the 1 "GET" request to "/user" returns status 200 with the following response
      """
      { "login": "alice" }
      """
    And the 1 "POST" request to "/orgs/acme/repos" returns status 201 with the following response
      """
      {
        "full_name": "acme/orders",
        "html_url": "https://github.com/acme/orders",
        "clone_url": "{{root}}/remote.git",
        "private": true
      }
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 0
    And the mocked api should have received 1 "POST" request to "/orgs/acme/repos"
    And the mocked api should have received 0 "POST" requests to "/user/repos"
    And the stdout JSON field "result.github.pushed" should be "true"

  @github_publish_owner_case
  Scenario: The owner matches the token's user case-insensitively
    Given the 1 "GET" request to "/user" returns status 200 with the following response
      """
      { "login": "ACME" }
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 0
    And the mocked api should have received 1 "POST" request to "/user/repos"

  @github_publish_visibility
  Scenario Outline: Visibility <flag> creates a <visibility> repository
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders <flag> -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.github.visibility" should be "<visibility>"
    And the 1 "POST" request for "/user/repos" json body should have the variable "private" with value "<private>"

    Examples:
      | flag                | visibility | private |
      | --visibility public | public     | false   |
      | --visibility PUBLIC | public     | false   |
      |                     | private    | true    |

  @github_publish_token_source
  Scenario Outline: The token comes from <source>
    Given the "GH_TOKEN" env var is <gh>
    And the "GITHUB_TOKEN" env var is set to "fake-github-token-1111"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 0
    And the 1 "GET" request for "/user" headers should have the variable "Authorization" with value "Bearer <token>"

    Examples:
      | source                          | gh                                  | token                  |
      | GH_TOKEN when both are set      | set to "fake-gh-token-0000"         | fake-gh-token-0000     |
      | GITHUB_TOKEN when GH_TOKEN unset | unset                               | fake-github-token-1111 |
      | GITHUB_TOKEN when GH_TOKEN empty | set to ""                           | fake-github-token-1111 |

  @github_publish_no_leak
  Scenario: The token never reaches output, logs, generated files or the git configuration
    Given the "LOG_LEVEL" env var is set to "debug"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 0
    And the stdout should not contain "fake-gh-token-0000"
    And the stderr should not contain "fake-gh-token-0000"
    And no file under "orders" should match "fake-gh-token"
    When I run "git remote get-url origin" in "orders"
    Then the stdout should contain "{{root}}/remote.git"
    And the stdout should not contain "fake-gh-token"

  @github_publish_text
  Scenario: Text output reports the commit and the pushed repository
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders"
    Then the exit code should be 0
    And the stdout should match "Committed [0-9a-f]{7} on main"
    And the stdout should contain "Pushed to https://github.com/acme/orders"
