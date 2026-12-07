#language: en
#utf-8

@all @agent @mcp @mcp_generate
Feature: Generate a project through the MCP new tool

  @mcp_generate_default
  Scenario: The new tool generates the same repository as the CLI
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/mcp"}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.schemaVersion" should be "1"
    And the response JSON field "result.structuredContent.command" should be "new"
    And the response JSON field "result.structuredContent.result.targetDir" should be "{{root}}/mcp"
    And the response JSON field "result.structuredContent.result.language" should be "go"
    And the response JSON field "result.structuredContent.result.entrypoint" should be "api"
    And the response JSON field "result.structuredContent.result.options.server" should be "fiber"
    And the response JSON field "result.structuredContent.result.options.auth" should be "jwt"
    And the response JSON field "result.structuredContent.result.dryRun" should be "false"
    And the response JSON field "result.content.0.text" should hold the JSON of the field "result.structuredContent"
    And the file "mcp/go.mod" should contain "module github.com/acme/orders"
    And the file "mcp/cmd/server/main.go" should exist
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir cli -o json"
    Then the exit code should be 0
    And I compare the files under "mcp" with the files of the same relative path under "cli"
    And the comparison should report no differences
    And I compare the files under "cli" with the files of the same relative path under "mcp"
    And the comparison should report no differences

  @mcp_generate_with
  Scenario: Integration blocks are passed with "with"
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", "with": ["postgres", "redis"]}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON array "result.structuredContent.result.integrations" should contain "postgres"
    And the response JSON array "result.structuredContent.result.integrations" should contain "redis"
    And the file "out/go.mod" should contain "module github.com/acme/orders"

  @mcp_generate_options
  Scenario: Block options are passed through the options map
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", "options": {"server": "gin", "auth": "none"}}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.result.options.server" should be "gin"
    And the response JSON field "result.structuredContent.result.options.auth" should be "none"
    And the file "out/go.mod" should contain "github.com/gin-gonic/gin"
    And the file "out/go.mod" should not contain "jwx"

  @mcp_generate_flat_options
  Scenario: Block options are passed as flat inputs like the CLI flags
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", "server": "gin", "auth": "none"}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.result.options.server" should be "gin"
    And the response JSON field "result.structuredContent.result.options.auth" should be "none"
    And the file "out/go.mod" should contain "github.com/gin-gonic/gin"
    And the file "out/go.mod" should not contain "jwx"

  @mcp_generate_flat_options
  Scenario: The dbSchema input sets the db-schema option
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", "with": ["postgres"], "dbSchema": "owned"}
      """
    Then the response JSON field "result.isError" should not exist
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres --db-schema owned --dir cli -o json"
    Then the exit code should be 0
    And I compare the files under "out" with the files of the same relative path under "cli"
    And the comparison should report no differences

  @mcp_generate_option_conflict
  Scenario: A flat input that contradicts the options map is invalid input
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", "server": "gin", "options": {"server": "fiber"}}
      """
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.command" should be "new"
    And the response JSON field "result.structuredContent.error.class" should be "invalid_input"
    And the response JSON field "result.structuredContent.error.code" should be "INIT-05400"
    And the response JSON field "result.structuredContent.error.field" should be "server"
    And the path "out" should not exist

  @mcp_generate_option_conflict
  Scenario: A flat input equal to the options map entry is accepted
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", "server": "gin", "options": {"server": "gin"}}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.result.options.server" should be "gin"

  @mcp_generate_dry_run
  Scenario: A dry run lists the files and writes nothing
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", "dryRun": true}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.result.dryRun" should be "true"
    And the response JSON array "result.structuredContent.result.created" should contain "go.mod"
    And the path "out" should not exist

  @mcp_generate_force
  Scenario: force generates into a non-empty directory and keeps unrelated files
    Given the file "existing/notes.txt" exists with content
      """
      keep me
      """
    And I save the content of the file "existing/notes.txt" as "notes"
    And I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/existing", "force": true}
      """
    Then the response JSON field "result.isError" should not exist
    And the file "existing/go.mod" should contain "module github.com/acme/orders"
    And the file "existing/notes.txt" should have the saved content "notes"

  @mcp_generate_git
  Scenario: git initializes the repository with one commit on main
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", "git": true}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.result.git.branch" should be "main"
    And the response JSON field "result.structuredContent.result.git.commit" should exist
    And the response JSON field "result.structuredContent.result.github" should not exist
    And the directory "out/.git" should exist

  @mcp_generate_github
  Scenario: github creates the repository and pushes main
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
        "private": false
      }
      """
    And I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", "github": "acme/orders", "visibility": "public"}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.result.github.repository" should be "acme/orders"
    And the response JSON field "result.structuredContent.result.github.visibility" should be "public"
    And the response JSON field "result.structuredContent.result.github.pushed" should be "true"
    And the 1 "POST" request for "/user/repos" json body should have the variable "private" with value "false"
    And the response should not contain "fake-gh-token-0000"

  @mcp_generate_github_error
  Scenario: A missing token comes back as the CLI's invalid_input error
    Given the "GH_TOKEN" env var is unset
    And the "GITHUB_TOKEN" env var is unset
    And I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out", "github": "acme/orders"}
      """
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.error.class" should be "invalid_input"
    And the response JSON field "result.structuredContent.error.code" should be "INIT-41400"
    And the path "out" should not exist

  @mcp_generate_entrypoints
  Scenario: Combined entrypoints are passed as one comma-separated string
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/mcp", "entrypoint": "worker,api", "with": ["rabbitmq"]}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.result.entrypoint" should be "api,worker"
    And the file "mcp/internal/integration/entrypoint/consumer/item.go" should exist
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with rabbitmq --dir cli -o json"
    Then the exit code should be 0
    And I compare the files under "mcp" with the files of the same relative path under "cli"
    And the comparison should report no differences
    And I compare the files under "cli" with the files of the same relative path under "mcp"
    And the comparison should report no differences

  @mcp_generate_worker_needs_api
  Scenario: The worker alone is rejected with the CLI error contract
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/mcp", "entrypoint": "worker"}
      """
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.error.class" should be "invalid_input"
    And the response JSON field "result.structuredContent.error.field" should be "entrypoint"
    And the response should contain "use --entrypoint api,worker"
    And the path "mcp" should not exist

  @mcp_generate_runtime
  Scenario: The runtime is passed with "runtime" and matches the CLI
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/mcp", "entrypoint": "api,worker", "runtime": "lambda"}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.result.runtime" should be "lambda"
    And the file "mcp/internal/infra/server/lambda/handler.go" should exist
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --runtime lambda --dir cli -o json"
    Then the exit code should be 0
    And I compare the files under "mcp" with the files of the same relative path under "cli"
    And the comparison should report no differences
    And I compare the files under "cli" with the files of the same relative path under "mcp"
    And the comparison should report no differences

  @mcp_generate_runtime_invalid
  Scenario: An unknown runtime is rejected with the CLI error contract
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/mcp", "runtime": "banana"}
      """
    Then the response JSON field "result.isError" should be "true"
    And the response JSON field "result.structuredContent.error.class" should be "invalid_input"
    And the response JSON field "result.structuredContent.error.field" should be "runtime"
    And the response should contain "use one of server, lambda"
    And the path "mcp" should not exist

  @mcp_generate_offline
  Scenario: The new tool still succeeds when tidy cannot run and carries the tidy warning
    Given the "GOPROXY" env var is set to "off"
    And the "GOMODCACHE" env var is set to "{{root}}/modcache"
    And I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/out"}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON array "result.structuredContent.result.warnings" should have 1 items where "code" is "INIT-48502"
    And the file "out/go.mod" should contain "github.com/gofiber/fiber"
