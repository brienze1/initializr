package mock

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
)

type ApiMock struct {
	server    *httptest.Server
	responses map[string]apiResponse
	headers   map[string]map[string]string
	bodies    map[string][]byte
	callCount map[string]int
	methods   map[string]int
	mu        sync.RWMutex
}

type apiResponse struct {
	body       []byte
	statusCode int
}

var apiInstance *ApiMock
var apiOnce sync.Once

func NewApiServer() *ApiMock {
	apiOnce.Do(func() {
		apiInstance = &ApiMock{}
		apiInstance.Reset()
		apiInstance.server = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			body, _ := io.ReadAll(request.Body)
			apiInstance.mu.Lock()
			countKey := request.Method + ":" + request.URL.Path
			apiInstance.callCount[countKey]++
			apiInstance.methods[request.Method]++
			key := requestKey(apiInstance.callCount[countKey], request.Method, request.URL.Path)
			headers := make(map[string]string, len(request.Header))
			for name, values := range request.Header {
				headers[http.CanonicalHeaderKey(name)] = values[0]
			}
			apiInstance.headers[key] = headers
			apiInstance.bodies[key] = body
			response, found := apiInstance.responses[key]
			apiInstance.mu.Unlock()

			if !found {
				response = apiResponse{statusCode: http.StatusNotImplemented, body: []byte(`{"message":"no mocked response for ` + key + `"}`)}
			}
			writer.Header().Set("Content-Type", "application/json")
			writer.WriteHeader(response.statusCode)
			_, _ = writer.Write(response.body)
		}))
	})
	return apiInstance
}

func (m *ApiMock) URL() string {
	return m.server.URL
}

func (m *ApiMock) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responses = make(map[string]apiResponse)
	m.headers = make(map[string]map[string]string)
	m.bodies = make(map[string][]byte)
	m.callCount = make(map[string]int)
	m.methods = make(map[string]int)
}

func (m *ApiMock) Close() {
	m.server.Close()
}

func (m *ApiMock) SetResponse(index int, method, path string, status int, body []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.responses[requestKey(index, method, path)] = apiResponse{statusCode: status, body: body}
}

func (m *ApiMock) GetRequestHeaders(index int, method, path string) (map[string]string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	headers, found := m.headers[requestKey(index, method, path)]
	return headers, found
}

func (m *ApiMock) GetRequestBody(index int, method, path string) ([]byte, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	body, found := m.bodies[requestKey(index, method, path)]
	return body, found
}

func (m *ApiMock) GetCallCount(method, path string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.callCount[method+":"+path]
}

func (m *ApiMock) GetMethodCount(method string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.methods[method]
}

func requestKey(index int, method, path string) string {
	return fmt.Sprintf("%s:%s:%d", method, path, index)
}
