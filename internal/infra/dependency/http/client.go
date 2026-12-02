package http

import (
	"net/http"
	"sync"
	"time"
)

const httpClientTimeout = 30 * time.Second

var httpClientOnce sync.Once
var httpClientInstance *http.Client

func GetHttpClient() *http.Client {
	if httpClientInstance == nil {
		httpClientOnce.Do(func() {
			httpClientInstance = &http.Client{Timeout: httpClientTimeout}
		})
	}
	return httpClientInstance
}
