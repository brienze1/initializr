package adapter

import "github.com/brienze1/initializr/internal/application/usecase"

type GitPersistence interface {
	usecase.CommitProject
	usecase.PushProject
}
