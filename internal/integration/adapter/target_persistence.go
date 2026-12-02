package adapter

import "github.com/brienze1/initializr/internal/application/usecase"

type TargetPersistence interface {
	usecase.InspectTarget
	usecase.WriteProject
	usecase.RestoreTarget
	usecase.ReadProject
	usecase.RemoveFiles
}
