package adapter

import "github.com/brienze1/initializr/internal/application/usecase"

type UpgradeValidator interface {
	usecase.ValidateUpgrade
}
