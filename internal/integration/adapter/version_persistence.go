package adapter

import "github.com/brienze1/initializr/internal/application/usecase"

type VersionPersistence interface {
	usecase.ReadVersion
}
