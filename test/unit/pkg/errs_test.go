package pkg_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/brienze1/initializr/pkg/errs"
)

func TestErrorStatusCodes(t *testing.T) {
	cause := errors.New("disk full")
	cases := []struct {
		name   string
		err    errs.BaseError
		status int
	}{
		{name: "bad request", err: errs.BadRequestError("invalid", "INIT-01400"), status: http.StatusBadRequest},
		{name: "conflict", err: errs.ConflictError("busy", "INIT-01409"), status: http.StatusConflict},
		{name: "storage", err: errs.StorageError(cause, "write failed", "INIT-03507"), status: http.StatusInsufficientStorage},
		{name: "internal", err: errs.InternalServerError(cause, "INIT-05500", "boom"), status: http.StatusInternalServerError},
		{name: "remote", err: errs.RemoteError(cause, "push failed", "INIT-45502"), status: http.StatusBadGateway},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.err.StatusCode() != c.status {
				t.Fatalf("status = %d, want %d", c.err.StatusCode(), c.status)
			}
			if c.err.Code() == "" || c.err.Description() == "" {
				t.Fatalf("code and description must be set: %+v", c.err)
			}
		})
	}
}

func TestStorageErrorUnwrapsCause(t *testing.T) {
	cause := errors.New("disk full")
	if !errors.Is(errs.StorageError(cause, "write failed", "INIT-03507"), cause) {
		t.Fatal("storage error must wrap its cause")
	}
}

func TestBadRequestKeepsDetails(t *testing.T) {
	err := errs.BadRequestError("invalid", "INIT-01400", errs.ErrorDetails{Attribute: "name", Messages: []string{"required"}})
	if len(err.Details()) != 1 || err.Details()[0].Attribute != "name" {
		t.Fatalf("details = %+v", err.Details())
	}
}

func TestRemoteErrorUnwrapsCause(t *testing.T) {
	cause := errors.New("connection refused")
	if !errors.Is(errs.RemoteError(cause, "push failed", "INIT-45502"), cause) {
		t.Fatalf("errors.Is(RemoteError(%v), cause) = false, want true", cause)
	}
}

func TestWithDetailsKeepsTheErrorAndAppendsDetails(t *testing.T) {
	cause := errors.New("refused")
	original := errs.RemoteError(cause, "push failed", "INIT-45502", errs.ErrorDetails{Attribute: "dir", Messages: []string{"rolled back"}})
	detailed := errs.WithDetails(original, errs.ErrorDetails{Attribute: "remoteCleanup", Messages: []string{"deleted acme/orders"}})
	if detailed.Code() != original.Code() || detailed.StatusCode() != original.StatusCode() || detailed.Description() != original.Description() {
		t.Fatalf("WithDetails code/status/description = %q/%d/%q, want %q/%d/%q", detailed.Code(), detailed.StatusCode(), detailed.Description(), original.Code(), original.StatusCode(), original.Description())
	}
	if len(detailed.Details()) != 2 || detailed.Details()[1].Attribute != "remoteCleanup" {
		t.Fatalf("WithDetails details = %+v, want 2 entries ending with remoteCleanup", detailed.Details())
	}
	if len(original.Details()) != 1 {
		t.Fatalf("original details after WithDetails = %+v, want 1 entry", original.Details())
	}
	if !errors.Is(detailed, cause) {
		t.Fatalf("errors.Is(WithDetails(...), %v) = false, want true", cause)
	}
}
