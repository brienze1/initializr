package validation

import (
	"context"

	"github.com/brienze1/initializr/internal/domain/entity"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/pkg/errs"
	"github.com/brienze1/initializr/pkg/logger"
)

const fieldModified = "modified"

type upgradeValidator struct{}

func NewUpgradeValidator() adapter.UpgradeValidator {
	return &upgradeValidator{}
}

func (u *upgradeValidator) Validate(ctx context.Context, plan entity.UpgradePlan) error {
	logger.Debug(ctx, "Started", plan.Conflicts)

	if plan.HasConflicts() {
		details := make([]errs.ErrorDetails, 0, len(plan.Conflicts))
		for _, path := range plan.Conflicts {
			details = append(details, errs.ErrorDetails{Attribute: fieldModified, Messages: []string{path}})
		}
		return errs.ConflictError("managed files were modified locally; use --force to overwrite them", "INIT-21409", details...)
	}

	logger.Debug(ctx, "Finished", plan.Conflicts)
	return nil
}
