package netutil

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/duke-git/lancet/v2/internal"
)

func TestNewHttpClientWithConfigTimeout(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestNewHttpClientWithConfigTimeout")

	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-time.After(2 * time.Second):
		}
	}))
	defer server.Close()
	defer close(release)

	client := NewHttpClientWithConfig(&HttpClientConfig{Timeout: 50 * time.Millisecond})
	resp, err := client.SendRequest(&HttpRequest{RawURL: server.URL, Method: "GET"})
	if err == nil {
		resp.Body.Close()
	}
	assert.IsNotNil(err)

	assert.Equal(defaultHttpClientConfig.Timeout, NewHttpClientWithConfig(nil).Client.Timeout)
}
