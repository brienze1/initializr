package http

import (
	"net/http"
	"sync"

	"github.com/brienze1/initializr/internal/infra/properties"
)

var httpClientOnce sync.Once
var httpClientInstance *http.Client

func GetHttpClient() *http.Client {
	if httpClientInstance == nil {
		httpClientOnce.Do(func() {
			httpClientInstance = &http.Client{Timeout: properties.Properties().GitHub.Timeout}
		})
	}
	return httpClientInstance
}
