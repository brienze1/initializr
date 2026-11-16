#language: en
#utf-8

@all @agent @version
Feature: Report the tool version

  @version_json
  Scenario: The version is reported as JSON
    When I run initializr with args "version -o json"
    Then the exit code should be 0
    And the stdout JSON field "schemaVersion" should be "1"
    And the stdout JSON field "command" should be "version"
    And the stdout JSON field "result.version" should be "dev"
    And the stdout JSON field "result.commit" should exist
    And the stdout JSON field "result.date" should exist

  @version_text
  Scenario: The version is reported as text
    When I run initializr with args "version"
    Then the exit code should be 0
    And the stdout should contain "dev"
