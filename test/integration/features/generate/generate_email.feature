#language: en
#utf-8

@all @email
Feature: The email block sends transactional email through one replaceable client, SMTP by default or Resend

  @email_default_provider
  Scenario: --with email defaults to the SMTP client on the standard library
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with email --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.integrations.0" should be "email"
    And the stdout JSON field "result.options.email-provider" should be "smtp"
    And the file "out/pkg/smtp/smtp.go" should exist
    And the path "out/pkg/resend" should not exist
    And the file "out/go.mod" should not contain "resend-go"

  @email_resend
  Scenario: --email-provider resend builds the client on the Resend SDK instead
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with email --email-provider resend --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.options.email-provider" should be "resend"
    And the file "out/pkg/resend/resend.go" should exist
    And the path "out/pkg/smtp" should not exist
    And the file "out/go.mod" should contain "github.com/resend/resend-go/v3"

  @email_errors
  Scenario Outline: <case> is rejected
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> --dir out -o json"
    Then the exit code should be 2
    And the stderr JSON field "error.field" should be "email-provider"
    And the stderr should contain "<message>"
    And the path "out" should not exist

    Examples:
      | case                            | args                                   | message                 |
      | An unknown email provider       | --with email --email-provider sendgrid | use one of smtp, resend |
      | An email provider without email | --email-provider resend                | not offered             |

  @email_mcp
  Scenario: The MCP new tool takes the email provider as a block option
    Given I start the MCP server
    When I call the MCP tool "new" with arguments:
      """
      {"language": "go", "name": "orders", "module": "github.com/acme/orders", "dir": "{{root}}/mcp", "with": ["email"], "options": {"email-provider": "resend"}}
      """
    Then the response JSON field "result.isError" should not exist
    And the response JSON field "result.structuredContent.result.options.email-provider" should be "resend"
    And the file "mcp/pkg/resend/resend.go" should exist

  @email_absent
  Scenario: Without email nothing of the block reaches the repository
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.options.email-provider" should not exist
    And the path "out/internal/integration/email" should not exist
    And the path "out/internal/infra/dependency/email" should not exist
    And the path "out/pkg/smtp" should not exist
    And the path "out/pkg/resend" should not exist
    And the path "out/.claude/skills/email.md" should not exist
    And the path "out/.claude/skills/mock-email.md" should not exist
    And the path "out/test/integration/steps/given_start_steps_test.go" should not exist
    And the file "out/.env.example" should not contain "EMAIL_"
    And the file "out/README.md" should not contain "EMAIL_"
    And the file "out/internal/application/service/create_item.go" should not contain "notifyItemCreated"
    And the file "out/.claude/skills/replacing-a-client.md" should not contain "## Email client"

  @email_files
  Scenario: --with email wires the item-created notification through the neutral sender
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with email --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/application/usecase/notify_item_created.go" should contain "NotifyItemCreated"
    And the file "out/internal/application/service/create_item.go" should contain "notifyItemCreated"
    And the file "out/internal/integration/adapter/email_sender.go" should contain "Send(ctx context.Context, msg email.Message) error"
    And the file "out/internal/integration/adapter/item_notifier.go" should contain "usecase.NotifyItemCreated"
    And the file "out/internal/integration/email/message.go" should contain "func (m Message) Validate() error"
    And the file "out/internal/integration/email/message.go" should contain "email send failed"
    And the file "out/internal/integration/email/template.go" should contain "go:embed"
    And the file "out/internal/integration/email/templates/item_created.txt" should exist
    And the file "out/internal/integration/email/templates/item_created.html" should exist
    And the file "out/internal/integration/sender/item_notifier.go" should contain "EML-01500"
    And the file "out/internal/integration/sender/smtp_sender.go" should contain "ErrSendFailed"
    And the path "out/internal/integration/sender/resend_sender.go" should not exist
    And the file "out/internal/infra/dependency/email/client.go" should contain "func GetEmailClient() smtp.Api"
    And the file "out/internal/infra/dependency/email/client.go" should contain "func SetEmailClient(client smtp.Api)"
    And the file "out/internal/infra/dependency/email/validate.go" should contain "EMAIL_NOTIFY_TO"
    And the file "out/internal/infra/dependency/email/validate.go" should contain "SMTP_HOST"
    And the file "out/internal/infra/dependency/integration/email_sender.go" should contain "func GetEmailSender() adapter.EmailSender"
    And the file "out/internal/infra/dependency/integration/item_notifier.go" should contain "func GetItemNotifier() adapter.ItemNotifier"
    And the file "out/internal/infra/dependency/application/create_item.go" should contain "integration.GetItemNotifier()"
    And the file "out/internal/infra/application.go" should contain "email.Validate()"
    And the file "out/internal/infra/properties/properties.go" should contain "EMAIL_FROM"
    And the file "out/internal/infra/properties/properties.go" should contain "SMTP_PORT"
    And the file "out/internal/infra/properties/properties.go" should not contain "RESEND_API_KEY"
    And the file "out/test/unit/pkg/smtp_test.go" should exist
    And the file "out/test/integration/mock/email.go" should contain "EmailClient"
    And the file "out/test/integration/steps/given_start_steps_test.go" should contain "starting the application with"
    And the file "out/test/integration/steps/then_email_steps_test.go" should exist
    And the file "out/test/integration/features/items/items_email.feature" should contain "@email_golden"
    And the file "out/test/integration/features/items/items_email.feature" should contain "EML-01500"
    And the file "out/test/integration/features/items/items_email.feature" should contain "EMAIL_NOTIFY_TO is required"
    And the file "out/test/integration/testdata/email/item_created.txt" should exist
    And the file "out/test/integration/testdata/email/item_created.html" should exist
    And the file "out/test/integration/testdata/email/item_created_escaped.html" should contain "&lt;b&gt;Bold&lt;/b&gt;"
    And the file "out/.env.example" should contain "EMAIL_FROM="
    And the file "out/.env.example" should contain "EMAIL_NOTIFY_TO="
    And the file "out/.env.example" should contain "SMTP_HOST="
    And the file "out/.env.example" should not contain "RESEND_API_KEY"
    And the file "out/README.md" should contain "EMAIL_NOTIFY_TO"
    And the file "out/CLAUDE.md" should contain ".claude/skills/email.md"
    And the file "out/CLAUDE.md" should contain ".claude/skills/pkg-smtp.md"
    And the file "out/CLAUDE.md" should contain ".claude/skills/mock-email.md"

  @email_resend_files
  Scenario: --email-provider resend swaps only the provider pieces
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with email --email-provider resend --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/sender/resend_sender.go" should contain "ErrSendFailed"
    And the path "out/internal/integration/sender/smtp_sender.go" should not exist
    And the file "out/internal/infra/dependency/email/client.go" should contain "func GetEmailClient() resend.Api"
    And the file "out/internal/infra/dependency/email/client.go" should contain "lifecycle.GetRegistry().Register("
    And the file "out/internal/infra/dependency/email/validate.go" should contain "RESEND_API_KEY"
    And the file "out/internal/infra/properties/properties.go" should contain "RESEND_API_KEY"
    And the file "out/internal/infra/properties/properties.go" should not contain "SMTP_HOST"
    And the file "out/test/unit/pkg/resend_test.go" should exist
    And the path "out/test/unit/pkg/smtp_test.go" should not exist
    And the file "out/.env.example" should contain "RESEND_API_KEY="
    And the file "out/.env.example" should not contain "SMTP_HOST"
    And the file "out/CLAUDE.md" should contain ".claude/skills/pkg-resend.md"
    And the file "out/CLAUDE.md" should not contain "pkg-smtp.md"

  @email_same_feature
  Scenario: Both providers ship the same email feature file and steps
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with email --dir smtp -o json"
    Then the exit code should be 0
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with email --email-provider resend --dir resend -o json"
    Then the exit code should be 0
    Given I save the content of the file "smtp/test/integration/features/items/items_email.feature" as "email_feature"
    And I save the content of the file "smtp/test/integration/steps/then_email_steps_test.go" as "email_steps"
    Then the file "resend/test/integration/features/items/items_email.feature" should have the saved content "email_feature"
    And the file "resend/test/integration/steps/then_email_steps_test.go" should have the saved content "email_steps"

  @email_single_construction
  Scenario Outline: With <provider> only the provider's own files reach its client package
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with email,rabbitmq,postgres --email-provider <provider> --dir out -o json"
    Then the exit code should be 0
    And no file under "out/internal/domain" should match "pkg/smtp|pkg/resend|resend-go"
    And no file under "out/internal/application" should match "pkg/smtp|pkg/resend|resend-go"
    And no file under "out/internal/integration" should match "resend-go"
    And no file under "out/internal/infra/server" should match "pkg/smtp|pkg/resend|resend-go"

    Examples:
      | provider |
      | smtp     |
      | resend   |

  @email_replacing_a_client
  Scenario Outline: replacing-a-client documents the <provider> email client getter
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with email --email-provider <provider> --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/replacing-a-client.md" should contain "## Email client"
    And the file "out/.claude/skills/replacing-a-client.md" should contain "internal/infra/dependency/email/client.go"
    And the file "out/.claude/skills/replacing-a-client.md" should contain "GetEmailClient() <provider>.Api"
    And the file "out/.claude/skills/replacing-a-client.md" should contain "SetEmailClient"
    And the file "out/.claude/skills/replacing-a-client.md" should contain "HTTP API"

    Examples:
      | provider |
      | smtp     |
      | resend   |

  @email_skills
  Scenario Outline: The <provider> selection ships the email skills and only its provider skill
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with email --email-provider <provider> --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/email.md" should contain "never log message bodies, codes or full addresses"
    And the file "out/.claude/skills/mock-email.md" should exist
    And the file "out/.claude/skills/pkg-<provider>.md" should exist
    And the path "out/.claude/skills/pkg-<other>.md" should not exist

    Examples:
      | provider | other  |
      | smtp     | resend |
      | resend   | smtp   |

  @email_otel
  Scenario: With otel every send is wrapped in the neutral send email span
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with email,otel --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/sender/traced.go" should contain "send email"
    And the file "out/internal/integration/sender/traced.go" should contain "email.recipient.count"
    And the file "out/internal/infra/dependency/integration/email_sender.go" should contain "sender.NewTracedSender("
    And the file "out/import-allowlist.txt" should contain "integration go.opentelemetry.io/otel"
    And the file "out/test/integration/features/telemetry/tracing.feature" should contain "send email"
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with email --dir plain -o json"
    Then the exit code should be 0
    And the path "plain/internal/integration/sender/traced.go" should not exist

  @email_worker_start_step
  Scenario: The start-failure step is shared by the worker and the email block
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --dir out -o json"
    Then the exit code should be 0
    And the file "out/test/integration/steps/given_start_steps_test.go" should contain "starting the application with"
    And the file "out/test/integration/steps/given_worker_steps_test.go" should not contain "starting the application with"
