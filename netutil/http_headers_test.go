package netutil

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/duke-git/lancet/v2/internal"
)

func TestSendRequestKeepsRequestHeaders(t *testing.T) {
	t.Parallel()

	assert := internal.NewAssert(t, "TestSendRequestKeepsRequestHeaders")

	var received http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received = r.Header
	}))
	defer server.Close()

	headers := http.Header{"X-Token": {"abc"}}
	resp, err := NewHttpClient().SendRequest(&HttpRequest{
		RawURL:   server.URL,
		Method:   "POST",
		Headers:  headers,
		FormData: url.Values{"a": {"1"}},
		File:     &File{Content: []byte("text"), FieldName: "file", FileName: "a.txt"},
	})
	assert.IsNil(err)
	resp.Body.Close()

	assert.Equal("abc", received.Get("X-Token"))
	assert.Equal("*/*", received.Get("Accept"))
	assert.Equal(http.Header{"X-Token": {"abc"}}, headers)
}
