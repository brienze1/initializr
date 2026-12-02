package adapter

import "github.com/brienze1/initializr/internal/application/usecase"

type ManifestPersistence interface {
	usecase.ReadManifest
	usecase.EncodeManifest
}
