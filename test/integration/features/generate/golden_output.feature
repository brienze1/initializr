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
