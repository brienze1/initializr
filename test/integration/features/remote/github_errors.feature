#language: en
#utf-8

@all @agent @remote @github_errors
Feature: Remote requests fail with typed errors before anything is written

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

  @github_errors_missing_token
  Scenario Outline: A missing token (<case>) is invalid input
    Given the "GH_TOKEN" env var is <gh>
    And the "GITHUB_TOKEN" env var is <github>
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 2
    And the stdout should be empty
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.code" should be "INIT-41400"
    And the stderr JSON field "error.field" should be "github"
    And the path "orders" should not exist
    And the mocked api should have received 0 "GET" requests
    And the mocked api should have received 0 "POST" requests

    Examples:
      | case              | gh            | github        |
      | both unset        | unset         | unset         |
      | both empty        | set to ""     | set to ""     |
      | blank GH_TOKEN    | set to "   "  | unset         |

  @github_errors_rejected_token
  Scenario: A token GitHub rejects is a remote failure
    Given the 1 "GET" request to "/user" returns status 401 with the following response
      """
      { "message": "Bad credentials" }
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 5
    And the stderr JSON field "error.class" should be "remote"
    And the stderr JSON field "error.code" should be "INIT-40502"
    And the stderr JSON field "error.field" should be "github"
    And the stderr should not contain "fake-gh-token-0000"
    And the path "orders" should not exist
    And the mocked api should have received 0 "POST" requests

  @github_errors_repository_exists
  Scenario: An existing repository is a target conflict
    Given the 1 "GET" request to "/repos/acme/orders" returns status 200 with the following response
      """
      { "full_name": "acme/orders", "html_url": "https://github.com/acme/orders", "private": true }
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 3
    And the stderr JSON field "error.class" should be "target_conflict"
    And the stderr JSON field "error.code" should be "INIT-41409"
    And the stderr JSON field "error.field" should be "github"
    And the path "orders" should not exist
    And the mocked api should have received 0 "POST" requests

  @github_errors_name_taken_on_create
  Scenario: A name taken between the preflight and the create is a target conflict and rolls back
    Given the 1 "POST" request to "/user/repos" returns status 422 with the following response
      """
      {
        "message": "Repository creation failed.",
        "errors": [
          { "resource": "Repository", "code": "custom", "field": "name", "message": "name already exists on this account" }
        ]
      }
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 3
    And the stderr JSON field "error.class" should be "target_conflict"
    And the stderr JSON field "error.code" should be "INIT-42409"
    And the path "orders" should not exist
    And the mocked api should have received 0 "DELETE" requests

  @github_errors_api_failure
  Scenario: GitHub answering with a server error is a remote failure
    Given the 1 "GET" request to "/user" returns status 503 with the following response
      """
      { "message": "Service Unavailable" }
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 5
    And the stderr JSON field "error.class" should be "remote"
    And the stderr JSON field "error.code" should be "INIT-41502"
    And the path "orders" should not exist

  @github_errors_unreachable
  Scenario: An unreachable GitHub API is a remote failure
    Given the "INITIALIZR_GITHUB_API_URL" env var is set to "http://127.0.0.1:1"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 5
    And the stderr JSON field "error.class" should be "remote"
    And the stderr JSON field "error.code" should be "INIT-41502"
    And the path "orders" should not exist

  @github_errors_invalid_repository
  Scenario Outline: An invalid --github value "<github>" is invalid input
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github <github> -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.code" should be "INIT-40400"
    And the stderr JSON field "error.field" should be "github"
    And the path "orders" should not exist
    And the mocked api should have received 0 "GET" requests

    Examples:
      | github                                         |
      | acme                                           |
      | acme/                                          |
      | /orders                                        |
      | acme/orders/extra                              |
      | -acme/orders                                   |
      | acme-/orders                                   |
      | ac--me/orders                                  |
      | acme/..                                        |
      | acme/.                                         |
      | acme/ord$rs                                    |
      | abcdefghijabcdefghijabcdefghijabcdefghij/orders |

  @github_errors_invalid_visibility
  Scenario Outline: <case> is invalid input on the visibility field
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.class" should be "invalid_input"
    And the stderr JSON field "error.code" should be "INIT-40400"
    And the stderr JSON field "error.field" should be "visibility"
    And the path "orders" should not exist
    And the mocked api should have received 0 "GET" requests

    Examples:
      | case                           | args                                          |
      | an unknown visibility          | --github acme/orders --visibility internal    |
      | a visibility without --github  | --visibility public                           |

  @github_errors_all_fields
  Scenario: Every invalid remote field is reported at once
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme --visibility secret -o json"
    Then the exit code should be 2
    And the stderr JSON array "error.details" should have 2 items
    And the stderr JSON array "error.details" should have 1 items where "field" is "github"
    And the stderr JSON array "error.details" should have 1 items where "field" is "visibility"
