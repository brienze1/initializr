#language: en
#utf-8

@all @typed_path_variables
Feature: Generated APIs declare a path variable once, with its kind, and read it typed

  @typed_path_variables_kinds
  Scenario: The kinds are one framework-free value each in pkg/varkind
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/pkg/varkind/kind.go" should contain "type Kind[T any] interface"
    And the file "out/pkg/varkind/kind.go" should contain "Parse(value string) (T, error)"
    And the file "out/pkg/varkind/kind.go" should contain "Rule() string"
    And the file "out/pkg/varkind/kind.go" should contain "PositiveInt"
    And the file "out/pkg/varkind/kind.go" should contain "Uint"
    And the file "out/pkg/varkind/kind.go" should contain "UUID"
    And the file "out/pkg/varkind/kind.go" should contain "Text"
    And the file "out/pkg/varkind/kind.go" should contain "Kind[uint64]"
    And the file "out/pkg/varkind/kind.go" should contain "Kind[uuid.UUID]"
    And the file "out/pkg/varkind/kind.go" should contain "Kind[string]"
    And the file "out/pkg/varkind/kind.go" should contain "must be a positive integer"
    And the file "out/pkg/varkind/kind.go" should contain "must be a non-negative integer"
    And the file "out/pkg/varkind/kind.go" should contain "must be a valid UUID"
    And the file "out/pkg/varkind/kind.go" should contain "must not be empty"
    And the file "out/pkg/varkind/kind.go" should contain "strconv.ParseUint(value, 10, 64)"
    And the file "out/pkg/varkind/kind.go" should contain "uuid.Parse"
    And the file "out/pkg/varkind/kind.go" should not contain "github.com/acme/orders"

  @typed_path_variables_var
  Scenario: A path variable validates with a detailed or a route-specific refusal and reads its value typed
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/entrypoint/pathvar/var.go" should contain "type key string"
    And the file "out/internal/integration/entrypoint/pathvar/var.go" should contain "func New[T any](kind varkind.Kind[T], name string) Var[T]"
    And the file "out/internal/integration/entrypoint/pathvar/var.go" should contain "func (v Var[T]) Validate(errorCode string) adapter.Middleware"
    And the file "out/internal/integration/entrypoint/pathvar/var.go" should contain "func (v Var[T]) ValidateWith(refusal error) adapter.Middleware"
    And the file "out/internal/integration/entrypoint/pathvar/var.go" should contain "func (v Var[T]) Get(ctx adapter.MiddlewareContext) T"
    And the file "out/internal/integration/entrypoint/pathvar/var.go" should contain "invalid path variable "
    And the file "out/internal/integration/entrypoint/pathvar/var.go" should contain "errs.ErrorDetails{Attribute: v.name, Messages: []string{v.kind.Rule()}}"
    And the file "out/internal/integration/entrypoint/pathvar/var.go" should contain "needs a non-nil refusal"
    And the file "out/internal/integration/entrypoint/pathvar/var.go" should contain "read without Validate"
    And the file "out/internal/integration/entrypoint/pathvar/var.go" should contain "ctx.PathParam("
    And the file "out/internal/integration/entrypoint/pathvar/var.go" should contain "github.com/acme/orders/pkg/varkind"
    And the path "out/internal/infra/dependency/entrypoint/pathvar.go" should not exist

  @typed_path_variables_removed
  Scenario Outline: A <server> API has no path-variable enum, validator or getter and reads no path variable untyped
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the path "out/internal/integration/entrypoint/enums" should not exist
    And the path "out/internal/integration/entrypoint/middleware/path_validator.go" should not exist
    And the path "out/internal/integration/adapter/path_validator.go" should not exist
    And the path "out/internal/infra/dependency/entrypoint/path_validator.go" should not exist
    And no file under "out/internal" should match "vartype|VarType|PathValidator|Locals\(.id.\)"
    And no file under "out/.claude/skills" should match "vartype|VarType|PathValidator"
    And the file "out/internal/integration/entrypoint/route/item_internal.go" should contain "func ItemInternal(controller adapter.ItemController) Routes"
    And the file "out/internal/integration/entrypoint/route/item.go" should contain "func Item(controller adapter.ItemController, scope adapter.ScopeValidator, payload adapter.PayloadValidator) Routes"
    And the file "out/internal/integration/adapter/item_controller.go" should contain "Get(ctx context.Context, id uuid.UUID) (*dto.Item, error)"
    And the file "out/internal/integration/adapter/item_controller.go" should contain "Update(ctx context.Context, id uuid.UUID, request dto.UpdateItem) (*dto.Item, error)"
    And the file "out/internal/integration/adapter/item_controller.go" should contain "Delete(ctx context.Context, id uuid.UUID) error"
    And the file "out/internal/integration/entrypoint/controller/item.go" should contain "id.String()"
    And the path "out/internal/integration/entrypoint/route/item_attachment.go" should not exist
    And the file "out/internal/integration/entrypoint/middleware/payload_validator.go" should contain "ctx.Locals(p.entity.Name(), entity)"
    And the file "out/internal/integration/entrypoint/route/item.go" should contain the text
    """
    *ctx.Locals("CreateItem").(*dto.CreateItem)
    """

    Examples:
      | server |
      | fiber  |
      | gin    |

  @typed_path_variables_s3
  Scenario Outline: A <server> API with s3 reads the item id of the attachment routes through the same declaration
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --with s3 --dir out -o json"
    Then the exit code should be 0
    And the file "out/internal/integration/entrypoint/route/item_attachment.go" should contain "itemId.Validate("
    And the file "out/internal/integration/entrypoint/route/item_attachment.go" should contain "ATT-05400"
    And the file "out/internal/integration/entrypoint/route/item_attachment.go" should contain "ATT-07400"
    And the file "out/internal/integration/entrypoint/route/item_attachment.go" should contain "ATT-09400"
    And the file "out/internal/integration/entrypoint/route/item_attachment.go" should contain "itemId.Get(ctx)"
    And the file "out/internal/integration/entrypoint/route/item_attachment.go" should not contain "PathValidator"
    And the file "out/internal/integration/adapter/item_attachment_controller.go" should contain "RequestUpload(ctx context.Context, id uuid.UUID, request dto.CreateAttachmentUpload)"
    And the file "out/internal/integration/adapter/item_attachment_controller.go" should contain "Confirm(ctx context.Context, id uuid.UUID, request dto.ConfirmAttachment)"
    And the file "out/internal/integration/adapter/item_attachment_controller.go" should contain "Download(ctx context.Context, id uuid.UUID)"
    And the file "out/internal/integration/entrypoint/controller/item_attachment.go" should contain "id.String()"
    And no file under "out/internal" should match "vartype|VarType|PathValidator|Locals\(.id.\)"

    Examples:
      | server |
      | fiber  |
      | gin    |

  @typed_path_variables_unit_test
  Scenario: The kinds ship with their pkg unit test and the entrypoint gets none
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/test/unit/pkg/varkind_test.go" should contain "package pkg_test"
    And the file "out/test/unit/pkg/varkind_test.go" should contain "varkind.PositiveInt.Parse"
    And the file "out/test/unit/pkg/varkind_test.go" should contain "varkind.Uint.Parse"
    And the file "out/test/unit/pkg/varkind_test.go" should contain "varkind.UUID.Parse"
    And the file "out/test/unit/pkg/varkind_test.go" should contain "varkind.Text.Parse"
    And the file "out/test/unit/pkg/varkind_test.go" should contain "18446744073709551616"
    And the file "out/test/unit/pkg/varkind_test.go" should contain "Rule()"
    And the path "out/test/unit/entrypoint" should not exist

  @typed_path_variables_skills
  Scenario Outline: The skills of a <server> API teach declare, validate and read typed, and list the old shapes as findings
    When I run initializr with args "new go --name orders --module github.com/acme/orders --server <server> --dir out -o json"
    Then the exit code should be 0
    And the file "out/.claude/skills/rest-router.md" should contain "pathvar.New(varkind."
    And the file "out/.claude/skills/rest-router.md" should contain "ValidateWith("
    And the file "out/.claude/skills/rest-router.md" should contain "itemId.Get(ctx)"
    And the file "out/.claude/skills/rest-router.md" should contain "type Kind[T any] interface"
    And the file "out/.claude/skills/rest-router.md" should contain "queryvar.New("
    And the file "out/.claude/skills/rest-router.md" should contain "formvar.New("
    And the file "out/.claude/skills/rest-router.md" should contain "controller that parses a path string"
    And the file "out/.claude/skills/rest-router.md" should contain "read without Validate"
    And the file "out/.claude/skills/rest-router.md" should not contain "typedValue"
    And the file "out/.claude/skills/controllers.md" should contain "itemId.Get(ctx)"
    And the file "out/.claude/skills/controllers.md" should contain "controller that parses a path string"
    And the file "out/.claude/skills/architecture.md" should contain "pathvar/"
    And the file "out/.claude/skills/architecture.md" should contain "varkind/"
    And the file "out/.claude/skills/dependency-injection.md" should contain "no getter and no injected validator"
    And the file "out/.claude/skills/unit-testing.md" should contain "varkind_test.go"
    And the file "out/.claude/commands/refactor-diff.md" should contain "**Path variables**"
    And no file under "out/.claude" should match "vartype|VarType|PathValidator"

    Examples:
      | server |
      | fiber  |
      | gin    |

  @typed_path_variables_own_skills
  Scenario: initializr's own skills and refactor command carry the new pattern and none of the old one
    Then the file "{{repo}}/.claude/commands/refactor-diff.md" should contain "**Path variables**"
    And the file "{{repo}}/.claude/skills/rest-router.md" should contain "pathvar.New(varkind."
    And no file under "{{repo}}/.claude/skills" should match "vartype|VarType|PathValidator"
    And no file under "{{repo}}/.claude/commands" should match "vartype|VarType|PathValidator"
    And no file under "{{repo}}/templates/go/claude" should match "vartype|VarType|PathValidator"
