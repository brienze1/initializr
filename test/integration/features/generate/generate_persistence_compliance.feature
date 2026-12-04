#language: en
#utf-8

@all @persistence_compliance
Feature: Shipped code follows the persistence, entity and logging rules it ships

  @persistence_compliance_http_client
  Scenario: The outbound HTTP client writes its log field maps inline
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir out -o json"
    Then the exit code should be 0
    And the file "out/pkg/http/client.go" should not contain "request := map[string]any"
    And the file "out/pkg/http/client.go" should contain the text
      """
      "http request failed", map[string]any{
      """
    And the file "out/pkg/http/client.go" should contain the text
      """
      "http response could not be read", map[string]any{
      """
    And the file "out/pkg/http/client.go" should contain the text
      """
      "http request finished", map[string]any{
      """

  @persistence_compliance_memory_cache
  Scenario: The in-memory item persistence writes its cache keys inline
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with redis --dir cache -o json"
    Then the exit code should be 0
    And the file "cache/internal/integration/persistence/memory/item.go" should not contain "itemCachePrefix"
    And the file "cache/internal/integration/persistence/memory/item.go" should contain the text
      """
      "item:"+id
      """

  @persistence_compliance_sql_cache
  Scenario: The SQL item persistence writes its cache keys inline
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres,redis --dir sqlcache -o json"
    Then the exit code should be 0
    And the file "sqlcache/internal/integration/persistence/item.go" should not contain "itemCachePrefix"
    And the file "sqlcache/internal/integration/persistence/item.go" should contain the text
      """
      "item:"+id
      """

  @persistence_compliance_sql_update
  Scenario: The SQL item persistence stores the whole entity and the model leaves timestamps to the entity
    When I run initializr with args "new go --name orders --module github.com/acme/orders --with postgres --dir sql -o json"
    Then the exit code should be 0
    And the file "sql/internal/integration/persistence/item.go" should not contain "Updates(map[string]any"
    And the file "sql/internal/integration/persistence/item.go" should contain the text
      """
      Select("*").Omit("created_at").Updates(model.NewItem(item))
      """
    And the file "sql/internal/integration/persistence/model/item.go" should contain "autoCreateTime:false"
    And the file "sql/internal/integration/persistence/model/item.go" should contain "autoUpdateTime:false"

  @persistence_compliance_job_lock
  Scenario: The worker job lock writes its key and stored value inline
    When I run initializr with args "new go --name orders --module github.com/acme/orders --entrypoint api,worker --with redis --dir worker -o json"
    Then the exit code should be 0
    And the file "worker/internal/integration/persistence/job_lock.go" should not contain "jobLockPrefix"
    And the file "worker/internal/integration/persistence/job_lock.go" should not contain "jobLockValue"
    And the file "worker/internal/integration/persistence/job_lock.go" should contain the text
      """
      "jobs:lock:"+job, "locked"
      """
