#language: en
#utf-8

@all @agent @vendor_neutrality
Feature: Generated repositories name no vendor beyond the modules they import

  @vendor_neutrality_selection
  Scenario Outline: A repository generated with <args> mentions only the vendors its selection imports
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> --dir repo -o json"
    Then the exit code should be 0
    And no file under "repo" should contain a term of the fixture "vendor_terms" not allowed by "<allowed>"

    Examples:
      | args                                                                                                  | allowed                                                                         |
      | --entrypoint api                                                                                      | server=fiber,auth=jwt                                                           |
      | --auth none                                                                                           | server=fiber,auth=none                                                          |
      | --server gin                                                                                          | server=gin,auth=jwt                                                             |
      | --with postgres                                                                                       | server=fiber,auth=jwt,postgres                                                  |
      | --with mysql                                                                                          | server=fiber,auth=jwt,mysql                                                     |
      | --with redis                                                                                          | server=fiber,auth=jwt,redis                                                     |
      | --with sqs                                                                                            | server=fiber,auth=jwt,sqs                                                       |
      | --with http-client                                                                                    | server=fiber,auth=jwt,http-client                                               |
      | --with rabbitmq                                                                                       | server=fiber,auth=jwt,rabbitmq                                                  |
      | --with otel                                                                                           | server=fiber,auth=jwt,otel                                                      |
      | --with s3                                                                                             | server=fiber,auth=jwt,s3                                                        |
      | --server gin --auth none --with s3,sqs,otel                                                           | server=gin,auth=none,s3,sqs,otel                                                |
      | --with dynamodb                                                                                       | server=fiber,auth=jwt,dynamodb                                                  |
      | --entrypoint api,worker --with rabbitmq                                                               | server=fiber,auth=jwt,worker,rabbitmq                                           |
      | --with email                                                                                          | server=fiber,auth=jwt,email                                                     |
      | --with email --email-provider resend                                                                  | server=fiber,auth=jwt,email,email-provider=resend                               |
      | --server gin --entrypoint api,worker --with postgres,mysql:b,redis,sqs,http-client,rabbitmq,otel      | server=gin,auth=jwt,worker,postgres,mysql,redis,sqs,http-client,rabbitmq,otel   |
      | --runtime lambda                                                                                      | server=fiber,auth=jwt,lambda                                                    |
      | --runtime lambda --server gin --entrypoint api,worker --with redis,otel                               | server=gin,auth=jwt,worker,lambda,redis,otel                                    |
      | --runtime lambda --deploy lambda-cloudformation --entrypoint api,worker --with sqs                    | server=fiber,auth=jwt,lambda,worker,sqs,deploy=lambda-cloudformation            |

  @vendor_neutrality_scope_guard
  Scenario: A selected block keeps its vendor-specific guidance
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with redis --dir repo -o json"
    Then the exit code should be 0
    And the file "repo/.claude/skills/pkg-redis.md" should contain "Redis"
    And the file "repo/.claude/skills/rest-router.md" should contain "Fiber"
