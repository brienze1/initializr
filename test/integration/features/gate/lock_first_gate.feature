#language: en
#utf-8

@all @gate @lock_first_gate
Feature: The shipped lock-first check enforces Rule 14 in a generated repository

  @lock_first_gate_fresh
  Scenario: A freshly generated repository passes the lock-first check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    When I run "go test ./test/unit/application/ -count=1 -v" in "repo"
    Then the exit code should be 0
    And the stdout should contain "--- PASS: TestLockFirst "
    And the stdout should contain "--- PASS: TestLockFirstDetector "

  @lock_first_gate_find_before_lock
  Scenario: A transaction that finds before it locks fails the check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/application/service/cancel_order.go" exists with content
      """
      package service

      import "context"

      func (s *cancelOrder) Cancel(ctx context.Context, id string) error {
      	return s.transaction.InTransaction(ctx, func(ctx context.Context) error {
      		order, err := s.findOrder.FindById(ctx, id)
      		if err != nil {
      			return err
      		}
      		if err := s.lock.Orders(ctx, id); err != nil {
      			return err
      		}
      		order.Cancel()
      		return s.updateOrder.Update(ctx, order)
      	})
      }
      """
    When I run "go test ./test/unit/application/ -count=1" in "repo"
    Then the exit code should be 1
    And the stdout should contain "cancel_order.go"
    And the stdout should contain "lock after another statement in InTransaction"

  @lock_first_gate_lock_outside_transaction
  Scenario: A lock called outside InTransaction fails the check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/application/service/touch_order.go" exists with content
      """
      package service

      import "context"

      func (s *touchOrder) Touch(ctx context.Context, id string) error {
      	if err := s.lock.Orders(ctx, id); err != nil {
      		return err
      	}
      	order, err := s.findOrder.FindById(ctx, id)
      	if err != nil {
      		return err
      	}
      	order.Touch()
      	return s.updateOrder.Update(ctx, order)
      }
      """
    When I run "go test ./test/unit/application/ -count=1" in "repo"
    Then the exit code should be 1
    And the stdout should contain "touch_order.go"
    And the stdout should contain "lock outside InTransaction"

  @lock_first_gate_method_value
  Scenario: A transaction body passed as a method value fails the check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/application/service/archive_order.go" exists with content
      """
      package service

      import "context"

      func (s *archiveOrder) Archive(ctx context.Context) error {
      	return s.transaction.InTransaction(ctx, s.archive)
      }

      func (s *archiveOrder) archive(ctx context.Context) error {
      	if err := s.lock.Orders(ctx, s.id); err != nil {
      		return err
      	}
      	return nil
      }
      """
    When I run "go test ./test/unit/application/ -count=1" in "repo"
    Then the exit code should be 1
    And the stdout should contain "archive_order.go"
    And the stdout should contain "lock outside InTransaction"

  @lock_first_gate_compliant
  Scenario: A transaction that takes its locks first passes the check
    When I run initializr with args "new go --name orders --module github.com/acme/orders --dir repo -o json"
    Then the exit code should be 0
    Given the file "repo/internal/application/service/cancel_order.go" exists with content
      """
      package service

      import "context"

      func (s *cancelOrder) Cancel(ctx context.Context, id, customerId string) error {
      	return s.transaction.InTransaction(ctx, func(ctx context.Context) error {
      		if err := s.lock.Customers(ctx, customerId); err != nil {
      			return err
      		}
      		if err := s.lock.Orders(ctx, id); err != nil {
      			return err
      		}
      		order, err := s.findOrder.FindById(ctx, id)
      		if err != nil {
      			return err
      		}
      		if !order.Cancel() {
      			return nil
      		}
      		return s.updateOrder.Update(ctx, order)
      	})
      }
      """
    When I run "go test ./test/unit/application/ -count=1" in "repo"
    Then the exit code should be 0
