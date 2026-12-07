#language: en
#utf-8

@all @gate @single_use_gate
Feature: The shipped single-use check enforces architecture principle 12 in a generated repository

  @single_use_gate_fresh
  Scenario: A freshly generated repository passes the single-use check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    When I run "go test ./test/unit/architecture/ -count=1 -v" in "repo"
    Then the exit code should be 0
    And the stdout should contain "--- PASS: TestSingleUse "
    And the stdout should contain "--- PASS: TestSingleUseDetector "

  @single_use_gate_one_caller
  Scenario: A private function called from one place fails the check, named with its file and line
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/application/service/extra.go" exists with content
      """
      package service

      func (s *extraService) Run() error {
      	return helper()
      }

      func helper() error {
      	return nil
      }
      """
    When I run "go test ./test/unit/architecture/ -count=1" in "repo"
    Then the exit code should be 1
    And the stdout should contain "internal/application/service/extra.go:7: helper is called from one place; write it inline (architecture.md principle 12)"

  @single_use_gate_two_callers
  Scenario: A private function called from two places passes the check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/application/service/extra.go" exists with content
      """
      package service

      func (s *extraService) Run() error {
      	return helper()
      }

      func (s *extraService) Again() error {
      	return helper()
      }

      func helper() error {
      	return nil
      }
      """
    When I run "go test ./test/unit/architecture/ -count=1" in "repo"
    Then the exit code should be 0

  @single_use_gate_goroutine
  Scenario: A private function started once with go passes the check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/application/service/extra.go" exists with content
      """
      package service

      func (s *extraService) Run() {
      	go helper()
      }

      func helper() {}
      """
    When I run "go test ./test/unit/architecture/ -count=1" in "repo"
    Then the exit code should be 0

  @single_use_gate_deferred
  Scenario: A private function deferred once passes the check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/application/service/extra.go" exists with content
      """
      package service

      func (s *extraService) Run() {
      	defer helper()
      }

      func helper() {}
      """
    When I run "go test ./test/unit/architecture/ -count=1" in "repo"
    Then the exit code should be 0

  @single_use_gate_recover
  Scenario: A private function whose body recovers a panic passes the check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/application/service/extra.go" exists with content
      """
      package service

      func (s *extraService) Run() error {
      	return guard()
      }

      func guard() (err error) {
      	if recovered := recover(); recovered != nil {
      		return nil
      	}
      	return nil
      }
      """
    When I run "go test ./test/unit/architecture/ -count=1" in "repo"
    Then the exit code should be 0

  @single_use_gate_defer_body
  Scenario: A private function that only uses defer in its body still fails the check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/application/service/extra.go" exists with content
      """
      package service

      import "sync"

      var mutex sync.Mutex

      func (s *extraService) Run() {
      	locked()
      }

      func locked() {
      	mutex.Lock()
      	defer mutex.Unlock()
      }
      """
    When I run "go test ./test/unit/architecture/ -count=1" in "repo"
    Then the exit code should be 1
    And the stdout should contain "locked is called from one place"

  @single_use_gate_table
  Scenario: Private functions listed together in a table pass the check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/application/service/extra.go" exists with content
      """
      package service

      var handlers = map[string]func() error{
      	"first":  first,
      	"second": second,
      }

      func first() error {
      	return nil
      }

      func second() error {
      	return nil
      }
      """
    When I run "go test ./test/unit/architecture/ -count=1" in "repo"
    Then the exit code should be 0

  @single_use_gate_route
  Scenario: A route handler passed once to Handle fails the check even beside other routes
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/integration/entrypoint/route/extra.go" exists with content
      """
      package route

      import "github.com/acme/orders/internal/integration/adapter"

      type extraRoute struct{}

      func (e *extraRoute) Register(app adapter.Router) {
      	app.Get("/first").Handle(e.first)
      	app.Get("/second").Handle(e.second)
      }

      func (e *extraRoute) first(ctx adapter.MiddlewareContext) error {
      	return nil
      }

      func (e *extraRoute) second(ctx adapter.MiddlewareContext) error {
      	return nil
      }
      """
    When I run "go test ./test/unit/architecture/ -count=1" in "repo"
    Then the exit code should be 1
    And the stdout should contain "first is called from one place"
    And the stdout should contain "second is called from one place"
