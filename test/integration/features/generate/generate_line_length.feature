#language: en
#utf-8

@all @agent @line_length
Feature: Generated repositories keep Go lines within 150 characters

  @line_length_makefile
  Scenario Outline: The Makefile installs golines and wraps lines right after sorting imports (<with>)
    When I run initializr with args "new go --name orders --module github.com/acme/orders <with> --dir out -o json"
    Then the exit code should be 0
    And the file "out/Makefile" should contain " sort-imports wrap-lines fix-struct-alignment "
    And the file "out/Makefile" should contain the text
      """
      $(GOBIN_DIR)/golines -w -m 150 --base-formatter="$(GOBIN_DIR)/goimports -local $(shell go list -m)" ./cmd ./internal ./pkg ./test
      """
    And the file "out/Makefile" should not contain "--no-reformat-tags"
    When I run "cat Makefile" in "out"
    Then the stdout should match "\tgo install golang.org/x/tools/cmd/goimports@v0\.52\.0\n\tgo install github\.com/segmentio/golines@v0\.13\.0\n"
    And the stdout should match "(?m)^wrap-lines:\n\t\$\(GOBIN_DIR\)/golines "
    And the stdout should match "\t\$\(MAKE\) sort-imports\n\t\$\(MAKE\) wrap-lines\n\t\$\(MAKE\) fix-struct-alignment\n"

    Examples:
      | with                                                         |
      | --entrypoint api                                             |
      | --with postgres,redis,sqs,http-client                        |
      | --server gin --entrypoint api,worker --with otel,mysql,rabbitmq |

  @line_length_gofmt
  Scenario Outline: Every generated Go file is already formatted (<with>)
    When I run initializr with args "new go --name orders --module github.com/acme/orders <with> --dir out -o json"
    Then the exit code should be 0
    When I run "gofmt -l ." in "out"
    Then the exit code should be 0
    And the stdout should be empty

    Examples:
      | with                                                         |
      | --entrypoint api                                             |
      | --with postgres,redis,sqs,http-client                        |
      | --server gin --entrypoint api,worker --with otel,mysql,rabbitmq |
      | --with postgres --db-schema owned                            |

  @line_length_docs
  Scenario: CLAUDE.md, README.md and the makefile skill document the 150-character limit
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/CLAUDE.md" should contain "| `make wrap-lines` | wraps Go lines longer than 150 characters (golines); a long string literal stays on one line |"
    And the file "out/CLAUDE.md" should contain "installs the tools (goimports, golines, betteralign, deadcode, govulncheck)"
    And the file "out/CLAUDE.md" should contain "the full quality gate (imports, line wrapping at 150, alignment,"
    And the file "out/README.md" should contain "make validate        # imports, line wrapping (150), struct alignment,"
    And the file "out/.claude/skills/makefile.md" should contain "### 1b. `make wrap-lines`"
    And the file "out/.claude/skills/makefile.md" should contain "**150**"
    And the file "out/.claude/skills/makefile.md" should contain "never extract it into a constant"
    And the file "out/.claude/skills/makefile.md" should contain "wrap-lines:"

  @line_length_editorconfig
  Scenario Outline: Every generated repository draws the editor guide at 150 for Go files (<with>)
    When I run initializr with args "new go --name orders --module github.com/acme/orders <with> --dir out -o json"
    Then the exit code should be 0
    And the file "out/.editorconfig" should contain the text
      """
      root = true

      [*.go]
      indent_style = tab
      indent_size = 4
      max_line_length = 150
      """

    Examples:
      | with                                                         |
      | --entrypoint api                                             |
      | --server gin --entrypoint api,worker --with otel,mysql,rabbitmq |
