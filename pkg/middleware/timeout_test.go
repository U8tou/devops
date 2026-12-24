package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
)

func TestTimeoutMiddlewarePropagatesClientCancellation(t *testing.T) {
	started := make(chan struct{})
	stopped := make(chan struct{})
	app := echo.New()
	app.POST("/work", func(c *echo.Context) error {
		close(started)
		<-c.Request().Context().Done()
		close(stopped)
		return nil
	}, Timeout(time.Minute))

	server := httptest.NewServer(app)
	defer server.Close()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/work", nil)
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		res, err := server.Client().Do(req)
		if res != nil {
			_ = res.Body.Close()
		}
		result <- err
	}()

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not start")
	}
	cancel()

	select {
	case <-stopped:
	case <-time.After(2 * time.Second):
		t.Fatal("client cancellation did not reach the Echo handler")
	}
}
