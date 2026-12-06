#language: en
#utf-8

@all @auth
Feature: Route groups and the authentication of the authenticated group

  @auth_default
  Scenario: Without --auth the authenticated group validates JWTs
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.options.auth" should be "jwt"
    And the file "out/internal/integration/entrypoint/middleware/authentication.go" should exist
    And the file "out/internal/integration/entrypoint/middleware/scope_validator.go" should exist
    And the file "out/internal/integration/webservice/jwk.go" should exist
    And the file "out/test/integration/features/items/items_auth.feature" should exist
    And the file "out/go.mod" should contain "github.com/lestrrat-go/jwx/v2"
    And the file "out/.env.example" should contain "JWKS_URL"

  @auth_none
  Scenario: --auth none keeps the groups, leaves an attachment point and no JWT code
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth none --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.options.auth" should be "none"
    And the file "out/internal/infra/dependency/entrypoint/authentication.go" should contain "attach your authentication middleware here"
    And the path "out/internal/integration/entrypoint/middleware/authentication.go" should not exist
    And the path "out/internal/integration/entrypoint/middleware/scope_validator.go" should not exist
    And the path "out/internal/integration/webservice/jwk.go" should not exist
    And the path "out/internal/application/usecase/list_jwk.go" should not exist
    And the path "out/test/integration/mock/jwks.go" should not exist
    And the path "out/test/integration/features/items/items_auth.feature" should not exist
    And the path "out/pkg/http" should not exist
    And the file "out/go.mod" should not contain "jwx"
    And the file "out/.env.example" should not contain "JWKS"
    And the file "out/test/integration/features/items/items_crud.feature" should not contain "token"
    And no file under "out/internal" should match "jwk|jwt|Jwk|Jwt"

  @auth_none_features
  Scenario: With --auth none no generated scenario asks for a token, whatever the integrations
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth none --with postgres,redis,sqs,http-client --dir out -o json"
    Then the exit code should be 0
    And no file under "out/test/integration/features" should match "contains a token"

  @auth_none_keeps_http_client
  Scenario: --auth none still ships the HTTP client when the http-client block needs it
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth none --with http-client --dir out -o json"
    Then the exit code should be 0
    And the file "out/pkg/http/client.go" should exist

  @auth_route_groups
  Scenario Outline: Every API has the public, authenticated and internal groups (<server>, <auth>)
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --auth <auth> --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/entrypoint/route/item_internal.go" should contain "internal.Group("
    And the file "out/internal/integration/entrypoint/middleware/api_key.go" should exist
    And the file "out/internal/integration/entrypoint/dto/route_requirement.go" should exist
    And the file "out/test/integration/features/items/items_internal.feature" should exist
    And the file "out/.env.example" should contain "INTERNAL_API_KEY="
    And the file "out/.env.example" should contain "INTERNAL_API_KEY_HEADER=X-Api-Key"
    And the file "out/internal/integration/entrypoint/route/router.go" should contain "/internal/v1"

    Examples:
      | server | auth |
      | fiber  | jwt  |
      | fiber  | none |
      | gin    | jwt  |
      | gin    | none |

  @auth_unknown
  Scenario: An unknown authentication is rejected
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth basic --dir out -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.field" should be "auth"
    And the stderr should contain "use one of jwt, none"
    And the path "out" should not exist
