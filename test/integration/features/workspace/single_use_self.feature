#language: en
#utf-8

@all @maintenance @single_use_self
Feature: initializr's own code passes the single-use check it ships

  @single_use_self_clean
  Scenario: The shipped check passes over a copy of initializr's own code
    Given an empty directory "self"
    When I run "cp -R {{repo}}/go.mod {{repo}}/go.sum {{repo}}/cmd {{repo}}/internal {{repo}}/pkg {{repo}}/scripts {{repo}}/test self/" in "."
    Then the exit code should be 0
    When I run "mkdir -p test/unit/architecture && cp {{repo}}/templates/go/base/test/unit/architecture/single_use_test.go.tmpl test/unit/architecture/single_use_test.go" in "self"
    Then the exit code should be 0
    When I run "go test ./test/unit/architecture/ -count=1 -v" in "self"
    Then the exit code should be 0
    And the stdout should contain "--- PASS: TestSingleUse "

  @single_use_self_detected
  Scenario: A single-use function added to initializr's own code fails the shipped check
    Given an empty directory "self"
    When I run "cp -R {{repo}}/go.mod {{repo}}/go.sum {{repo}}/cmd {{repo}}/internal {{repo}}/pkg {{repo}}/scripts {{repo}}/test self/" in "."
    Then the exit code should be 0
    When I run "mkdir -p test/unit/architecture && cp {{repo}}/templates/go/base/test/unit/architecture/single_use_test.go.tmpl test/unit/architecture/single_use_test.go" in "self"
    Then the exit code should be 0
    When I run "printf 'func extraSingleUse() {}\nfunc ExtraCaller() { extraSingleUse() }\n' >> pkg/errs/base_error.go" in "self"
    Then the exit code should be 0
    When I run "go test ./test/unit/architecture/ -count=1" in "self"
    Then the exit code should be 1
    And the stdout should contain "pkg/errs/base_error.go"
    And the stdout should contain "extraSingleUse is called from one place; write it inline (architecture.md principle 12)"
