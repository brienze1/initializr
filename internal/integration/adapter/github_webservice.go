package adapter

import "github.com/brienze1/initializr/internal/application/usecase"

type GitHubWebservice interface {
	usecase.FindAccount
	usecase.EnsureRepositoryAvailable
	usecase.CreateRepository
	usecase.DeleteRepository
}
