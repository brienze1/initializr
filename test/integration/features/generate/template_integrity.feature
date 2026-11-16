#language: en
#utf-8

@all @maintenance @template_integrity
Feature: Template trees stay consistent with the catalog

  @template_no_collisions
  Scenario Outline: The <block> overlay only adds files, it never replaces a base file
    Then the directory "{{repo}}/templates/go/blocks/<block>" should exist
    And no file under "{{repo}}/templates/go/blocks/<block>" has the same relative path as a file under "{{repo}}/templates/go/base"

    Examples:
      | block       |
      | api         |
      | postgres    |
      | redis       |
      | sqs         |
      | http-client |

  @template_block_skills
  Scenario Outline: The <block> block ships its skill set
    Then the directory "{{repo}}/templates/go/claude/skills/blocks/<block>" should exist
    And the file "{{repo}}/templates/go/claude/skills/blocks/<block>/<skill>" should exist

    Examples:
      | block    | skill            |
      | api      | controllers.md   |
      | api      | webservices.md   |
      | api      | mock-api.md      |
      | postgres | persistence.md   |
      | redis    | mock-redis.md    |
      | sqs      | publishers.md    |

  @template_catalog_overlays
  Scenario: Every available block in the catalog has an overlay folder
    When I run initializr with args "catalog -o json"
    Then the exit code should be 0
    And the stdout JSON array "result.languages.0.blocks" should have 5 items where "status" is "available"
    And the directory "{{repo}}/templates/go/blocks/api" should exist
    And the directory "{{repo}}/templates/go/blocks/postgres" should exist
    And the directory "{{repo}}/templates/go/blocks/redis" should exist
    And the directory "{{repo}}/templates/go/blocks/sqs" should exist
    And the directory "{{repo}}/templates/go/blocks/http-client" should exist
