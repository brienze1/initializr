#language: en
#utf-8

@all @lambda_deploy_gate
Feature: Lambda repositories with deploy artifacts are green on arrival and build their image

  Scenario Outline: A lambda repository generated with <with> validates, lints its stack and builds its image
    When I run initializr with args "new go --name orders --module github.com/acme/orders --runtime lambda --deploy lambda-cloudformation <with> --dir repo --git -o json"
    Then the exit code should be 0
    When I run "make setup" in "repo"
    Then the exit code should be 0
    When I run "make validate" in "repo"
    Then the exit code should be 0
    When I run "git status --porcelain" in "repo"
    Then the exit code should be 0
    And the stdout should be empty
    When I run "make bdd" in "repo"
    Then the exit code should be 0
    When I run "docker build --platform linux/arm64 -t orders:gate ." in "repo"
    Then the exit code should be 0

    @gate
    Examples:
      | with                              |
      | --entrypoint api,worker --with sqs |

    @gate_full
    Examples:
      | with                                                            |
      | --entrypoint api                                                |
      | --server gin --auth none --with postgres,redis,otel,http-client |
      | --entrypoint api,worker --with s3,sqs                           |
