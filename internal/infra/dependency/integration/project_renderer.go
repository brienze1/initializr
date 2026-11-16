package integration

import (
	"sync"

	"github.com/brienze1/initializr/internal/infra/dependency/assets"
	"github.com/brienze1/initializr/internal/integration/adapter"
	"github.com/brienze1/initializr/internal/integration/renderer"
)

var projectRendererOnce sync.Once
var projectRendererInstance adapter.ProjectRenderer

func GetProjectRenderer() adapter.ProjectRenderer {
	if projectRendererInstance == nil {
		projectRendererOnce.Do(func() {
			projectRendererInstance = renderer.NewProjectRenderer(assets.GetTemplates())
		})
	}
	return projectRendererInstance
}
