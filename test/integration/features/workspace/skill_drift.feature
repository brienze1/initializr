#language: en
#utf-8

@all @maintenance @skill_drift
Feature: initializr's own skills never drift from the shipped ones

  @skill_drift_go
  Scenario Outline: Every shipped Go skill under <set> is identical to the one this repository uses
    When I compare the files under "{{repo}}/templates/go/claude/skills/<set>" with the files of the same name under "{{repo}}/.claude/skills"
    Then the comparison should report no differences

    Examples:
      | set                  |
      | core                 |
      | blocks               |
      | options/server/fiber |
      | options/email-provider/smtp |

  @skill_drift_shared
  Scenario: Every shipped language-neutral skill is identical to the one this repository uses
    When I compare the files under "{{repo}}/templates/shared/claude/skills" with the files of the same relative path under "{{repo}}/.claude/skills"
    Then the comparison should report no differences

  @skill_drift_detected
  Scenario: A changed skill is reported by name
    Given I copy "{{repo}}/.claude/skills" to "copy"
    And I append "drift" to the file "copy/entities.md"
    When I compare the files under "{{repo}}/templates/go/claude/skills" with the files of the same name under "copy"
    Then the comparison should report a difference for "entities.md"
