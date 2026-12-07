#language: en
#utf-8

@all @generated_repo_gate
Feature: Generated repositories are green on arrival

  Scenario Outline: A repository generated with <with> builds, passes its own tests and is unchanged by make validate
    When I run initializr with args "new go --name orders --module github.com/acme/orders <with> --dir repo --git -o json"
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
    When I run "make unit" in "repo"
    Then the exit code should be 0
    Given I save the content of the file "repo/go.mod" as "go_mod"
    And I save the content of the file "repo/go.sum" as "go_sum"
    When I run "go mod tidy" in "repo"
    Then the exit code should be 0
    And the file "repo/go.mod" should have the saved content "go_mod"
    And the file "repo/go.sum" should have the saved content "go_sum"

    @gate
    Examples:
      | with                                  |
      | --entrypoint api                      |
      | --with postgres                       |
      | --with redis                          |
      | --with sqs                            |
      | --with http-client                    |
      | --with postgres,redis,sqs,http-client |
      | --with mysql                          |
      | --with otel,postgres,redis,sqs,http-client |
      | --with email                          |
      | --with email --email-provider resend  |
      | --with s3                             |
      | --with dynamodb                       |

    @gate_full
    Examples:
      | with                              |
      | --with postgres,redis             |
      | --with postgres,sqs               |
      | --with postgres,http-client       |
      | --with redis,sqs                  |
      | --with redis,http-client          |
      | --with sqs,http-client            |
      | --with postgres,redis,sqs         |
      | --with postgres,redis,http-client |
      | --with postgres,sqs,http-client   |
      | --with redis,sqs,http-client      |
      | --server gin                      |
      | --server gin --with postgres,redis,sqs,http-client |
      | --auth none                       |
      | --with mysql:orders,mysql:catalog |
      | --with postgres --db-schema owned |
      | --with postgres:orders,mysql:catalog,redis --db-schema orders=owned |
      | --server gin --with mysql,redis,sqs |
      | --auth none --server gin --with postgres,redis,sqs,http-client |
      | --entrypoint api,worker           |
      | --with sqs,rabbitmq               |
      | --server gin --entrypoint api,worker --with postgres,rabbitmq,redis |
      | --auth none --entrypoint api,worker --with mysql,sqs,rabbitmq |
      | --entrypoint api,worker --with rabbitmq,http-client,redis |
      | --auth none --entrypoint api,worker --with rabbitmq,http-client |
      | --with otel                       |
      | --server gin --auth none --with otel |
      | --auth none --with otel,http-client |
      | --server gin --entrypoint api,worker --with otel,mysql,redis,rabbitmq |
      | --auth none --server gin --entrypoint api,worker --with otel,sqs,rabbitmq,postgres:orders,mysql:catalog |
      | --server gin --with email         |
      | --auth none --with email,http-client |
      | --entrypoint api,worker --with email,rabbitmq,redis |
      | --with email,postgres,sqs         |
      | --with email,otel                 |
      | --server gin --auth none --with email,otel,mysql,redis,sqs,http-client |
      | --server gin --auth none --with email,otel --email-provider resend |
      | --entrypoint api,worker --with email,rabbitmq,postgres --email-provider resend |
      | --server gin --auth none --with s3 |
      | --with postgres,redis,s3 --db-schema owned |
      | --server gin --with mysql,sqs,s3 --db-schema owned |
      | --entrypoint api,worker --with otel,s3,rabbitmq,redis |
      | --auth none --with otel,s3,http-client |
      | --with dynamodb,redis,sqs         |
      | --server gin --with dynamodb:orders,postgres:catalog |
      | --auth none --entrypoint api,worker --with dynamodb,rabbitmq |
      | --with otel,dynamodb,http-client  |
      | --with dynamodb:orders,dynamodb:audit |
      | --with dynamodb,email,otel     |
      | --with dynamodb,s3,otel        |

  Scenario Outline: A Lambda repository generated with <with> is green and builds its bootstrap
    When I run initializr with args "new go --name orders --module github.com/acme/orders <with> --dir repo --git -o json"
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
    When I run "make unit" in "repo"
    Then the exit code should be 0
    Given I save the content of the file "repo/go.mod" as "go_mod"
    And I save the content of the file "repo/go.sum" as "go_sum"
    When I run "go mod tidy" in "repo"
    Then the exit code should be 0
    And the file "repo/go.mod" should have the saved content "go_mod"
    And the file "repo/go.sum" should have the saved content "go_sum"
    When I run "make build-lambda" in "repo"
    Then the exit code should be 0
    And the file "repo/bin/bootstrap" should exist

    @gate
    Examples:
      | with                                                      |
      | --runtime lambda                                          |
      | --runtime lambda --entrypoint api,worker --with redis     |

    @gate_full
    Examples:
      | with                                                                                  |
      | --runtime lambda --server gin                                                         |
      | --runtime lambda --server gin --entrypoint api,worker --with otel,postgres,sqs        |
      | --runtime lambda --auth none --entrypoint api,worker --with rabbitmq,mysql            |
      | --runtime lambda --with otel,http-client                                              |
      | --runtime lambda --entrypoint api,worker --with s3,sqs                                |
      | --runtime lambda --deploy lambda-cloudformation --with dynamodb,s3                    |
