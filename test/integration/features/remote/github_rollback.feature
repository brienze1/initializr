#language: en
#utf-8

@all @agent @remote @rollback @github_rollback
Feature: A failed remote step leaves the target and GitHub as they were found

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

  @github_rollback_create_failure
  Scenario: A failed create removes everything generated, .git included
    Given the 1 "POST" request to "/user/repos" returns status 500 with the following response
      """
      { "message": "Server Error" }
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 5
    And the stderr JSON field "error.class" should be "remote"
    And the stderr JSON field "error.code" should be "INIT-43502"
    And the stderr JSON array "error.details" should contain an item where "field" is "dir" and "message" is "rolled back"
    And the stderr JSON array "error.details" should have 0 items where "field" is "remoteCleanup"
    And the path "orders" should not exist
    And the mocked api should have received 0 "DELETE" requests

  @github_rollback_push_failure
  Scenario: A failed push deletes the repository this run created and restores the target
    Given the 1 "POST" request to "/user/repos" returns status 201 with the following response
      """
      {
        "full_name": "acme/orders",
        "html_url": "https://github.com/acme/orders",
        "clone_url": "{{root}}/missing.git",
        "private": true
      }
      """
    And the 1 "DELETE" request to "/repos/acme/orders" returns status 204
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 5
    And the stderr JSON field "error.class" should be "remote"
    And the stderr JSON field "error.code" should be "INIT-45502"
    And the stderr JSON array "error.details" should contain an item where "field" is "dir" and "message" is "rolled back"
    And the stderr JSON array "error.details" should contain an item where "field" is "remoteCleanup" and "message" is "deleted acme/orders"
    And the mocked api should have received 1 "DELETE" request to "/repos/acme/orders"
    And the 1 "DELETE" request for "/repos/acme/orders" headers should have the variable "Authorization" with value "Bearer fake-gh-token-0000"
    And the path "orders" should not exist

  @github_rollback_cleanup_failure
  Scenario: A repository that cannot be deleted is reported, never hidden
    Given the 1 "POST" request to "/user/repos" returns status 201 with the following response
      """
      {
        "full_name": "acme/orders",
        "html_url": "https://github.com/acme/orders",
        "clone_url": "{{root}}/missing.git",
        "private": true
      }
      """
    And the 1 "DELETE" request to "/repos/acme/orders" returns status 403 with the following response
      """
      { "message": "Must have admin rights to Repository." }
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --github acme/orders -o json"
    Then the exit code should be 5
    And the stderr JSON field "error.code" should be "INIT-45502"
    And the stderr JSON array "error.details" should contain an item where "field" is "remoteCleanup" and "message" is "failed: delete acme/orders by hand"
    And the path "orders" should not exist

  @github_rollback_keeps_existing
  Scenario: Rolling back a forced run keeps every pre-existing file
    Given the file "target/notes.txt" exists with content
      """
      keep me
      """
    And I save the content of the file "target/notes.txt" as "notes"
    And the 1 "POST" request to "/user/repos" returns status 500 with the following response
      """
      { "message": "Server Error" }
      """
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir target --force --github acme/orders -o json"
    Then the exit code should be 5
    And the file "target/notes.txt" should have the saved content "notes"
    And the path "target/.git" should not exist
    And the directory "target" should contain only the files
      """
      notes.txt
      """
