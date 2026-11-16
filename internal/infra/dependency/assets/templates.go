package assets

import (
	"io/fs"
	"sync"

	"github.com/brienze1/initializr"
)

var templatesOnce sync.Once
var templatesInstance fs.FS

func GetTemplates() fs.FS {
	if templatesInstance == nil {
		templatesOnce.Do(func() {
			templatesInstance = initializr.Templates
		})
	}
	return templatesInstance
}

func SetTemplates(templates fs.FS) {
	templatesOnce.Do(func() {})
	templatesInstance = templates
}
