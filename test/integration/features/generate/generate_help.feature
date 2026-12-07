#language: en
#utf-8

@all @generate_help
Feature: Terminal help comes from the one command contract shared with agents

  @generate_help_new
  Scenario Outline: new --help describes --<flag> with the unified help text
    When I run initializr with args "new --help"
    Then the exit code should be 0
    And the stdout should contain "initializr new <language> [flags]"
    And the stdout should match "--<flag><kind> +<help>\n"

    Examples:
      | flag       | kind     | help                                                                                                                                  |
      | name       | \sstring | project name \(lowercase letters, digits and dashes\)                                                                                 |
      | module     | \sstring | Go module path, e\.g\. github\.com/acme/orders                                                                                        |
      | dir        | \sstring | target directory \(default \./<name>\)                                                                                                |
      | entrypoint | \sstring | entrypoint blocks, comma-separated \(default api\), e\.g\. api,worker                                                                 |
      | with       | \sstrings | integration blocks, comma-separated or repeated                                                                                      |
      | auth       | \sstring | authentication of the api's authenticated route group: jwt or none \(default jwt\)                                                    |
      | db-schema  | \sstring | who owns each database schema: external or owned, for all instances or per instance \(orders=owned,catalog=external\); default external |
      | email-provider | \sstring | email client of the email block: smtp or resend \(default smtp\)                                                                   |
      | server     | \sstring | HTTP server of the api entrypoint: fiber or gin \(default fiber\)                                                                     |
      | dry-run    |          | list the files without writing anything                                                                                               |
      | force      |          | generate into a non-empty directory                                                                                                   |
      | git        |          | initialize a git repository on main with one commit of the generated files                                                            |
      | github     | \sstring | create the GitHub repository owner/name and push main \(implies git; token from GH_TOKEN or GITHUB_TOKEN\)                            |
      | visibility | \sstring | visibility of the GitHub repository: private or public \(default private\)                                                            |

  @generate_help_catalog
  Scenario: catalog --help shows the unified description
    When I run initializr with args "catalog --help"
    Then the exit code should be 0
    And the stdout should contain "List the languages, blocks and block options that can be generated"
    And the stdout should contain "initializr catalog [flags]"
