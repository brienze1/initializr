#language: en
#utf-8

@all @agent @generated_docs
Feature: Generated docs and the example feature match the generated code

  @generated_docs_auth
  Scenario: CLAUDE.md describes JWT authentication only when it is generated
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir jwt -o json"
    Then the exit code should be 0
    And the file "jwt/CLAUDE.md" should contain "REST API with JWT authentication"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth none --dir none -o json"
    Then the exit code should be 0
    And the file "none/CLAUDE.md" should not contain "JWT"
    And the file "none/CLAUDE.md" should contain "no authentication on the authenticated route group"

  @generated_docs_compose
  Scenario Outline: CLAUDE.md lists the compose targets whenever the Makefile has them (<with>)
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with <with> --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/Makefile" should contain "compose-up:"
    And the file "repo/CLAUDE.md" should contain "| `make compose-up` / `make compose-down` |"

    Examples:
      | with     |
      | rabbitmq |
      | redis    |

  @generated_docs_compose
  Scenario: Without containerised dependencies neither the Makefile nor CLAUDE.md mention compose
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with http-client --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/Makefile" should not contain "compose-up"
    And the file "repo/CLAUDE.md" should not contain "compose-up"

  @generated_docs_check_imports
  Scenario: CLAUDE.md and README.md document the import-boundary check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/CLAUDE.md" should contain "| `make check-imports` |"
    And the file "repo/CLAUDE.md" should contain "import-allowlist.txt"
    And the file "repo/README.md" should contain "make check-imports"
    And the file "repo/README.md" should contain "import-allowlist.txt"

  @generated_docs_items_crud
  Scenario: With JWT the example feature has an indented Background separated from the first scenario
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/test/integration/features/items/items_crud.feature" should contain the text
      """
      Feature: Item CRUD

        Background:
          Given the header contains a token with the scopes "items:read items:write"

        @items_create
        Scenario: Creates an item
      """

  @generated_docs_items_crud
  Scenario: With JWT and the outbound validation both Background steps are indented
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with http-client --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/test/integration/features/items/items_crud.feature" should contain the text
      ```
      Feature: Item CRUD

        Background:
          Given the header contains a token with the scopes "items:read items:write"
          And the "POST" request to "/v1/validate-item" returns status 200 with the following response
            """
            {"valid": true}
            """

        @items_create
        Scenario: Creates an item
      ```

  @generated_docs_items_crud
  Scenario: Without authentication the outbound validation alone forms the Background
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth none --with http-client --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/test/integration/features/items/items_crud.feature" should contain the text
      ```
      Feature: Item CRUD

        Background:
          Given the "POST" request to "/v1/validate-item" returns status 200 with the following response
            """
            {"valid": true}
            """

        @items_create
        Scenario: Creates an item
      ```

  @generated_docs_items_crud
  Scenario: Without authentication or outbound validation there is no Background
    When I run initializr with args "new go --name orders --module github.com/acme/orders --auth none --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/test/integration/features/items/items_crud.feature" should not contain "Background"
    And the file "repo/test/integration/features/items/items_crud.feature" should contain the text
      """
      Feature: Item CRUD

        @items_create
        Scenario: Creates an item
      """
