#language: en
#utf-8

@all @items_enrichment
Feature: Items are validated by the outbound API before they are stored

  Background:
    Given the header contains a token with the scopes "items:read items:write"

  @enrichment_ok
  Scenario: The outbound API receives the item and approves it
    Given the "POST" request to "/v1/validate-item" returns status 200 with the following response
      """
      {"valid": true}
      """
    When I call "POST" "/v1/items" with the following payload
      """
      {"name": "Checked", "description": "Approved"}
      """
    Then the status returned should be 201
    And the "POST" request to "/v1/validate-item" should have been called 1 times
    And the 1 "POST" request for "/v1/validate-item" json body should have the variable "name" with value "Checked"
    And the 1 "POST" request for "/v1/validate-item" json body should have the variable "description" with value "Approved"

  @enrichment_rejected
  Scenario Outline: An outbound <case> returns 502 and stores nothing
    Given <arrangement>
    When I call "POST" "/v1/items" with the following payload
      """
      {"name": "Refused"}
      """
    Then the status returned should be 502
    And the response should contain the field "error.code" equal to "<code>"
    When I call "GET" "/v1/items"
    Then the response should contain the field "items" array length equal to 0

    Examples:
      | case      | arrangement                                                              | code      |
      | rejection | the "POST" request to "/v1/validate-item" returns status 422 after "0s"  | ENR-04502 |
      | timeout   | the "POST" request to "/v1/validate-item" returns status 200 after "2s"  | ENR-03502 |
