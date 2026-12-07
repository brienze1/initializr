#language: en
#utf-8

@all @s3
Feature: The s3 block stores item attachments through presigned URLs behind one replaceable client getter

  @s3_example_files
  Scenario: --with s3 generates the storage port, its adapter, the attachment routes and the in-process fake
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with s3 --dir out -o json"
    Then the exit code should be 0
    And the stdout JSON field "result.integrations.0" should be "s3"
    And the file "out/pkg/aws/s3.go" should contain "type S3HelperAdapter interface"
    And the file "out/pkg/aws/s3.go" should contain "type S3Clients struct"
    And the file "out/pkg/aws/s3.go" should contain "ErrObjectNotFound"
    And the file "out/internal/domain/entity/attachment.go" should contain "func AttachmentStagingKey(itemId, uploadId string) string"
    And the file "out/internal/domain/entity/attachment.go" should contain "func AttachmentKey(itemId string) string"
    And the file "out/internal/domain/entity/attachment.go" should contain "ContentDisposition()"
    And the file "out/internal/domain/entity/attachment_policy.go" should contain "type AttachmentPolicy struct"
    And the file "out/internal/domain/entity/item.go" should contain "func (i *Item) Attach(attachment Attachment)"
    And the file "out/internal/application/usecase/presign_attachment_upload.go" should contain "type PresignAttachmentUpload interface"
    And the file "out/internal/application/usecase/find_stored_object.go" should contain "type FindStoredObject interface"
    And the file "out/internal/application/usecase/copy_stored_object.go" should contain "type CopyStoredObject interface"
    And the file "out/internal/application/usecase/delete_stored_object.go" should contain "type DeleteStoredObject interface"
    And the file "out/internal/application/usecase/presign_attachment_download.go" should contain "type PresignAttachmentDownload interface"
    And the file "out/internal/application/usecase/validate_attachment.go" should contain "type ValidateAttachment interface"
    And the file "out/internal/integration/validator/attachment.go" should contain "func NewAttachmentValidator() adapter.AttachmentValidator"
    And the file "out/internal/application/service/request_attachment_upload.go" should exist
    And the file "out/internal/application/service/confirm_attachment.go" should exist
    And the file "out/internal/application/service/get_attachment_download.go" should exist
    And the file "out/internal/integration/adapter/attachment_persistence.go" should contain "type AttachmentPersistence interface"
    And the file "out/internal/integration/persistence/attachment.go" should contain "func NewAttachmentPersistence(s3 aws.S3HelperAdapter) adapter.AttachmentPersistence"
    And the file "out/internal/integration/persistence/attachment.go" should contain "ATT-02404"
    And the file "out/internal/integration/persistence/attachment.go" should contain "STO-01500"
    And the file "out/internal/integration/persistence/attachment.go" should contain "STO-02500"
    And the file "out/internal/integration/persistence/attachment.go" should contain "STO-03500"
    And the file "out/internal/integration/entrypoint/route/item_attachment.go" should contain "/:id/attachment/upload-url"
    And the file "out/internal/integration/entrypoint/route/item_attachment.go" should contain "/:id/attachment/download-url"
    And the file "out/internal/integration/entrypoint/route/item_attachment.go" should contain "ATT-08400"
    And the file "out/internal/integration/entrypoint/route/item_attachment.go" should contain "Handle(func(ctx adapter.MiddlewareContext) error {"
    And the file "out/internal/integration/entrypoint/route/item_attachment.go" should not contain "Handle(i."
    And the file "out/internal/integration/entrypoint/route/router.go" should contain "itemAttachment"
    And the file "out/internal/integration/entrypoint/controller/item_attachment.go" should exist
    And the file "out/internal/integration/entrypoint/dto/item.go" should contain "attachment,omitempty"
    And the file "out/internal/integration/entrypoint/validator/custom.go" should contain "file_name"
    And the file "out/internal/infra/dependency/integration/attachment_persistence.go" should contain "func GetAttachmentPersistence() adapter.AttachmentPersistence"
    And the file "out/internal/infra/dependency/server/router.go" should contain "route.ItemAttachment("
    And the file "out/internal/infra/dependency/application/delete_item.go" should contain "integration.GetAttachmentPersistence()"
    And the file "out/test/integration/mock/s3.go" should contain "func NewS3("
    And the file "out/test/integration/features/items/items_attachments.feature" should contain "@items_attachments"
    And the file "out/test/unit/domain/attachment_test.go" should exist
    And the file "out/go.mod" should contain "github.com/aws/aws-sdk-go-v2/service/s3"

  @s3_getter
  Scenario: One getter builds the S3 client and its presign client, overriding the endpoint only when set
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with s3 --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/database/s3.go" should contain "func GetS3() aws.S3Clients"
    And the file "out/internal/infra/dependency/database/s3.go" should contain "func SetS3(clients aws.S3Clients)"
    And the file "out/internal/infra/dependency/database/s3.go" should contain "s3.NewPresignClient("
    And the file "out/internal/infra/dependency/database/s3.go" should contain "lifecycle.GetRegistry().Register("
    And the file "out/internal/infra/dependency/database/s3.go" should contain "UsePathStyle"
    And the file "out/internal/infra/dependency/database/s3.go" should contain "endpoint != "
    And the file "out/internal/infra/dependency/database/s3.go" should not contain "otelaws"
    And the file "out/test/integration/steps/step_definitions_test.go" should contain "database.SetS3(aws.S3Clients{Client: test.s3, Presign: test.s3})"

  @s3_sdk_boundary
  Scenario: The S3 SDK is imported only by pkg/aws, the getter and the test fake
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with s3,sqs,postgres --dir out -o json"
    Then the exit code should be 0
    And no file under "out/internal/domain" should match "aws-sdk-go-v2"
    And no file under "out/internal/application" should match "aws-sdk-go-v2"
    And no file under "out/internal/integration" should match "aws-sdk-go-v2"
    And the file "out/internal/infra/dependency/database/s3.go" should contain "github.com/aws/aws-sdk-go-v2/service/s3"
    And the file "out/pkg/aws/s3.go" should contain "github.com/aws/aws-sdk-go-v2/service/s3"
    And the file "out/test/integration/mock/s3.go" should contain "github.com/aws/aws-sdk-go-v2/service/s3"

  @s3_otel
  Scenario: With otel the S3 client is traced through the AWS SDK middleware
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with otel,s3 --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/dependency/database/s3.go" should contain "otelaws.AppendMiddlewares(&awsConfig.APIOptions)"
    And the file "out/go.mod" should contain "go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws"

  @s3_otel_scope_guard
  Scenario: Without otel no AWS SDK instrumentation is required
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with s3 --dir out -o json"
    Then the exit code should be 0
    And the file "out/go.mod" should not contain "otelaws"

  @s3_configuration
  Scenario: --with s3 adds the storage and attachment settings with local defaults
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with s3 --dir out -o json"
    Then the exit code should be 0
    And the file "out/.env.example" should contain "AWS_REGION=us-east-1"
    And the file "out/.env.example" should contain "S3_ENDPOINT_URL=http://localhost:9100"
    And the file "out/.env.example" should contain "S3_USE_PATH_STYLE=true"
    And the file "out/.env.example" should contain "ATTACHMENTS_BUCKET=orders-attachments"
    And the file "out/.env.example" should contain "ATTACHMENTS_UPLOAD_URL_TTL=5m"
    And the file "out/.env.example" should contain "ATTACHMENTS_DOWNLOAD_URL_TTL=1m"
    And the file "out/.env.example" should contain "ATTACHMENTS_MAX_SIZE=10485760"
    And the file "out/.env.example" should contain "ATTACHMENTS_ALLOWED_CONTENT_TYPES=application/pdf,image/png,image/jpeg,text/plain"
    And the file "out/.env.example" should contain "AWS_ACCESS_KEY_ID=local"
    And the file "out/.env.example" should contain "AWS_SECRET_ACCESS_KEY=local"
    And the file "out/.env.example" should not contain "ITEMS_QUEUE_URL"
    And the file "out/internal/infra/properties/properties.go" should contain "S3_ENDPOINT_URL"
    And the file "out/internal/infra/properties/properties.go" should contain "ATTACHMENTS_ALLOWED_CONTENT_TYPES"
    And the file "out/internal/infra/properties/properties.go" should not contain "ItemsQueueUrl"
    And the file "out/README.md" should contain "ATTACHMENTS_BUCKET"
    And the file "out/README.md" should contain "S3_ENDPOINT_URL"

  @s3_sqs_shared
  Scenario: sqs and s3 share the region and keep separate endpoints
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with sqs,s3 --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/infra/properties/properties.go" should contain "ItemsQueueUrl"
    And the file "out/internal/infra/properties/properties.go" should contain "S3EndpointUrl"
    And the file "out/.env.example" should contain "AWS_ENDPOINT_URL=http://localhost:9324"
    And the file "out/.env.example" should contain "S3_ENDPOINT_URL=http://localhost:9100"
    And the file "out/pkg/aws/sqs.go" should contain "type loggerAdapter interface"
    And the file "out/pkg/aws/s3.go" should not contain "type loggerAdapter interface"

  @s3_local_mock
  Scenario: Local development runs the storage calls against seeded mocks
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with s3 --dir out -o json"
    Then the exit code should be 0
    And the file "out/docker-compose.yml" should contain "ghcr.io/brienze1/lyrebird:0.2.9"
    And the file "out/docker-compose.yml" should contain "9100:8080"
    And the file "out/docker-compose.yml" should contain "9101:9090"
    And the file "out/docker-compose.yml" should contain "./local/lyrebird:/config:ro"
    And the file "out/local/lyrebird/s3.yaml" should contain "x-amz-copy-source"
    And the file "out/local/lyrebird/s3.yaml" should contain "/orders-attachments/uploads/*/*"
    And the file "out/local/lyrebird/s3.yaml" should contain "/orders-attachments/items/*/attachment"
    And the file "out/Makefile" should contain "compose-up:"
    And the file "out/README.md" should contain "stateless"

  @s3_migrations
  Scenario Outline: An owned <kind> schema gets the attachment columns
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with <kind>,s3 --db-schema owned --dir out -o json"
    Then the exit code should be 0
    And the file "out/migrations/000002_add_item_attachment.up.sql" should contain "attachment_file_name"
    And the file "out/migrations/000002_add_item_attachment.up.sql" should contain "attachment_content_type"
    And the file "out/migrations/000002_add_item_attachment.up.sql" should contain "attachment_size"
    And the file "out/migrations/000002_add_item_attachment.up.sql" should contain "attachment_uploaded_at <timestamp>"
    And the file "out/migrations/000002_add_item_attachment.down.sql" should contain "attachment_uploaded_at"
    And the file "out/internal/integration/persistence/model/item.go" should contain "column:attachment_file_name"

    Examples:
      | kind     | timestamp   |
      | postgres | TIMESTAMPTZ |
      | mysql    | DATETIME(6) |

  @s3_migrations_scope_guard
  Scenario Outline: <case> gets no attachment migration
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> --dir out -o json"
    Then the exit code should be 0
    And the path "<path>" should not exist

    Examples:
      | case                         | args                                                                   | path                                                  |
      | An external schema           | --with postgres,s3                                                     | out/migrations                                        |
      | An owned non-primary database | --with postgres:orders,mysql:catalog,s3 --db-schema catalog=owned     | out/migrations/catalog/000002_add_item_attachment.up.sql |
      | An owned schema without s3   | --with postgres --db-schema owned                                      | out/migrations/000002_add_item_attachment.up.sql      |

  @s3_events
  Scenario: Item events carry the attachment
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with s3,rabbitmq --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/publisher/dto/item_payload.go" should contain "attachment,omitempty"
    And the file "out/internal/application/service/confirm_attachment.go" should contain "itemeventtype.Updated"

  @s3_bdd_files
  Scenario: The generated suite ships the storage steps and the attachment scenarios
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with s3 --dir out -o json"
    Then the exit code should be 0
    And the file "out/test/integration/steps/given_storage_steps_test.go" should contain "the storage is unavailable"
    And the file "out/test/integration/steps/given_storage_steps_test.go" should contain "the storage fails to delete objects"
    And the file "out/test/integration/steps/when_storage_steps_test.go" should contain "I upload"
    And the file "out/test/integration/steps/when_storage_steps_test.go" should contain "I download the url"
    And the file "out/test/integration/steps/then_storage_steps_test.go" should contain "the storage should contain the object"
    And the file "out/test/integration/steps/then_storage_steps_test.go" should contain "the storage should not contain the object"
    And the file "out/test/integration/features/items/items_attachments.feature" should contain "@attachments_upload_confirm"
    And the file "out/test/integration/features/items/items_attachments.feature" should contain "@attachments_download"
    And the file "out/test/integration/features/items/items_attachments.feature" should contain "@attachments_confirm_too_large"
    And the file "out/test/integration/features/items/items_attachments.feature" should contain "@attachments_confirm_cleanup_failure"
    And the file "out/test/integration/features/items/items_attachments.feature" should contain "@attachments_delete_item_storage_failure"
    And the file "out/test/integration/features/items/items_attachments.feature" should contain "ATT-04404"

  @s3_no_url_logging
  Scenario: Presigned URLs never reach a log call
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with s3 --dir out -o json"
    Then the exit code should be 0
    And no file under "out/internal/integration" should match "[Ll]ogger\.[A-Za-z]+\([^)]*[Uu]rl"
    And no file under "out/pkg/aws" should match "[Ll]ogger\.[A-Za-z]+\([^)]*[Uu]rl"
    And the file "out/internal/integration/entrypoint/controller/item_attachment.go" should contain "expires_at"

  @s3_skills
  Scenario: --with s3 ships the storage skills and routes them in CLAUDE.md
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with s3 --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/storage.md" should exist
    And the file "out/.claude/skills/mock-s3.md" should exist
    And the file "out/.claude/skills/pkg-aws-s3.md" should exist
    And the path "out/.claude/skills/pkg-aws.md" should not exist
    And the file "out/CLAUDE.md" should contain ".claude/skills/storage.md"
    And the file "out/CLAUDE.md" should contain ".claude/skills/mock-s3.md"
    And the file "out/CLAUDE.md" should contain ".claude/skills/pkg-aws-s3.md"

  @s3_scope_guard
  Scenario Outline: Without s3 (<args>) nothing of the block is generated
    When I run initializr with args "new go --name orders --module github.com/acme/orders <args> --dir out -o json"
    Then the exit code should be 0
    And the path "out/pkg/aws/s3.go" should not exist
    And the path "out/internal/infra/dependency/database/s3.go" should not exist
    And the path "out/internal/domain/entity/attachment.go" should not exist
    And the path "out/local" should not exist
    And the path "out/.claude/skills/storage.md" should not exist
    And the file "out/internal/domain/entity/item.go" should not contain "Attachment"
    And the file "out/internal/integration/entrypoint/dto/item.go" should not contain "attachment"
    And no file under "out" should match "lyrebird|ATTACHMENTS_|S3_ENDPOINT_URL"

    Examples:
      | args                    |
      | --entrypoint api        |
      | --with sqs              |
      | --with postgres,rabbitmq |
