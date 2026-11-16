#language: en
#utf-8

@all @health
Feature: Health check

  @health_ok
  Scenario: The health check answers without a token
    Given the header is empty
    When I call "GET" "/health"
    Then the status returned should be 200
    And the response should contain the field "status" equal to "ok"
