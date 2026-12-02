#language: en
#utf-8

@all @items_auth
Feature: Item endpoints require a valid token with the right scope

  @auth_missing
  Scenario: A request without a token is rejected with 401
    Given the header is empty
    When I call "GET" "/v1/items"
    Then the status returned should be 401
    And the response should contain the field "error.code" equal to "AUT-01401"

  @auth_invalid
  Scenario Outline: A token that is <case> is rejected with 401
    Given the header contains a token signed with the "<key>" key and the claims
      """
      {"sub": "bdd-user", "scope": "items:read", <claims>}
      """
    When I call "GET" "/v1/items"
    Then the status returned should be 401
    And the response should contain the field "error.code" equal to "AUT-02401"

    Examples:
      | case                     | key    | claims                                  |
      | expired                  | rsa    | "exp": {{now-120}}                      |
      | not yet valid            | rsa    | "exp": {{now+3600}}, "nbf": {{now+120}} |
      | signed by an unknown key | forged | "exp": {{now+3600}}                     |
      | signed with HS256        | hs256  | "exp": {{now+3600}}                     |
      | unsigned                 | none   | "exp": {{now+3600}}                     |

  @auth_skew
  Scenario: A token that expired within the clock skew is still accepted
    Given the header contains a token signed with the "rsa" key and the claims
      """
      {"sub": "bdd-user", "scope": "items:read", "exp": {{now-10}}}
      """
    When I call "GET" "/v1/items"
    Then the status returned should be 200

  @auth_scope
  Scenario Outline: A token without the <scope> scope gets 403 on <method> <path>
    Given the header contains a token with the scopes "<granted>"
    When I call "<method>" "<path>" with the following payload
      """
      {"name": "Item"}
      """
    Then the status returned should be 403
    And the response should contain the field "error.code" equal to "AUT-03403"

    Examples:
      | scope       | granted     | method | path                                           |
      | items:read  | items:write | GET    | /v1/items                                      |
      | items:read  | items:write | GET    | /v1/items/00000000-0000-0000-0000-000000000000 |
      | items:write | items:read  | POST   | /v1/items                                      |
      | items:write | items:read  | PUT    | /v1/items/00000000-0000-0000-0000-000000000000 |
      | items:write | items:read  | DELETE | /v1/items/00000000-0000-0000-0000-000000000000 |

  @auth_issuer_audience
  Scenario Outline: The <claim> claim is checked when configured
    Given the "<variable>" env var is set to "expected"
    And the header contains a token signed with the "rsa" key and the claims
      """
      {"sub": "bdd-user", "scope": "items:read", "exp": {{now+3600}}, "<claim>": "<value>"}
      """
    When I call "GET" "/v1/items"
    Then the status returned should be <status>

    Examples:
      | claim | variable     | value    | status |
      | iss   | JWT_ISSUER   | expected | 200    |
      | iss   | JWT_ISSUER   | other    | 401    |
      | aud   | JWT_AUDIENCE | expected | 200    |
      | aud   | JWT_AUDIENCE | other    | 401    |

  @auth_rotation
  Scenario: A token signed by a rotated key triggers one key refetch
    Given the header contains a token with the scopes "items:read"
    And I call "GET" "/v1/items"
    And the JWKS endpoint serves the keys "rsa,rotated"
    And the header contains a token signed with the "rotated" key and the claims
      """
      {"sub": "bdd-user", "scope": "items:read", "exp": {{now+3600}}}
      """
    When I call "GET" "/v1/items"
    Then the status returned should be 200

  @auth_keys_unavailable
  Scenario: Requests fail with 503 when the key set cannot be loaded
    Given the clock is advanced by "11m"
    And the JWKS endpoint returns status 500
    And the header contains a token with the scopes "items:read"
    When I call "GET" "/v1/items"
    Then the status returned should be 503
