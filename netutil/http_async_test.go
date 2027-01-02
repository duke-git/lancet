package netutil

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/duke-git/lancet/v2/internal"
)

func TestAsyncSendRequestErrorDoesNotSendResponse(t *testing.T) {
	t.Parallel()

	t.Run("unbuffered channels on validation error", func(t *testing.T) {
		t.Parallel()

		assert := internal.NewAssert(t, "TestAsyncSendRequestErrorDoesNotSendResponse/validation")

		respCh := make(chan *http.Response)
		errCh := make(chan error)

		NewHttpClient().AsyncSendRequest(&HttpRequest{
			RawURL: "",
			Method: http.MethodGet,
		}, respCh, errCh)

		select {
		case err := <-errCh:
			assert.IsNotNil(err)
		case resp := <-respCh:
			t.Fatalf("expected error, got response %v", resp)
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for error")
		}

		// After reporting the error, the goroutine must exit instead of blocking on respCh <- nil.
		select {
		case resp := <-respCh:
			t.Fatalf("unexpected response sent after error: %v", resp)
		case <-time.After(50 * time.Millisecond):
		}
	})

	t.Run("unbuffered channels on localhost connection error", func(t *testing.T) {
		t.Parallel()

		assert := internal.NewAssert(t, "TestAsyncSendRequestErrorDoesNotSendResponse/connection")

		closedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		closedURL := closedServer.URL
		closedServer.Close()

		respCh := make(chan *http.Response)
		errCh := make(chan error)

		NewHttpClient().AsyncSendRequest(&HttpRequest{
			RawURL: closedURL,
			Method: http.MethodGet,
		}, respCh, errCh)

		select {
		case err := <-errCh:
			assert.IsNotNil(err)
		case resp := <-respCh:
			t.Fatalf("expected error, got response %v", resp)
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for error")
		}

		select {
		case resp := <-respCh:
			t.Fatalf("unexpected response sent after error: %v", resp)
		case <-time.After(50 * time.Millisecond):
		}
	})

	t.Run("buffered channels with mixed success and failure", func(t *testing.T) {
		t.Parallel()

		assert := internal.NewAssert(t, "TestAsyncSendRequestErrorDoesNotSendResponse/mixed")

		liveServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		}))
		defer liveServer.Close()

		closedServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		closedURL := closedServer.URL
		closedServer.Close()

		respCh := make(chan *http.Response, 2)
		errCh := make(chan error, 2)

		NewHttpClient().AsyncSendRequest(&HttpRequest{
			RawURL: liveServer.URL,
			Method: http.MethodGet,
		}, respCh, errCh)

		NewHttpClient().AsyncSendRequest(&HttpRequest{
			RawURL: closedURL,
			Method: http.MethodGet,
		}, respCh, errCh)

		var gotResp, gotErr int
		for i := 0; i < 2; i++ {
			select {
			case resp := <-respCh:
				if resp == nil {
					t.Fatal("received nil response from respCh")
				}
				body, err := io.ReadAll(resp.Body)
				resp.Body.Close()
				assert.IsNil(err)
				assert.Equal(http.StatusOK, resp.StatusCode)
				assert.Equal("ok", string(body))
				gotResp++
			case err := <-errCh:
				assert.IsNotNil(err)
				gotErr++
			case <-time.After(5 * time.Second):
				t.Fatal("timed out waiting for async requests")
			}
		}

		assert.Equal(1, gotResp)
		assert.Equal(1, gotErr)

		select {
		case resp := <-respCh:
			t.Fatalf("unexpected extra response in respCh: %v", resp)
		case err := <-errCh:
			t.Fatalf("unexpected extra error in errCh: %v", err)
		case <-time.After(50 * time.Millisecond):
		}
	})
}
