#language: en
#utf-8

@all @golden
Feature: The default generation does not change by accident

  @golden_default
  Scenario: The default invocation reproduces the golden output byte for byte (dependency lockfiles excluded)
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    When I run "shasum -a 256 -c --quiet {{repo}}/test/integration/testdata/golden/default.sha256" in "out"
    Then the exit code should be 0
    When I run "find . -type f ! -path ./go.mod ! -path ./go.sum | LC_ALL=C sort | diff - {{repo}}/test/integration/testdata/golden/default.files" in "out"
    Then the exit code should be 0

  @golden_runtime_server
  Scenario: An explicit server runtime reproduces the golden output byte for byte
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime server --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.runtime" should be "server"
    When I run "shasum -a 256 -c --quiet {{repo}}/test/integration/testdata/golden/default.sha256" in "out"
    Then the exit code should be 0
    When I run "find . -type f ! -path ./go.mod ! -path ./go.sum | LC_ALL=C sort | diff - {{repo}}/test/integration/testdata/golden/default.files" in "out"
    Then the exit code should be 0
