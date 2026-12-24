package middleware

import (
	"net/http/httptest"
	"testing"

	"pkg/conf"

	"github.com/labstack/echo/v5"
)

func TestRequestTokenQueryIsOptIn(t *testing.T) {
	previous := conf.Auth
	conf.Auth.TokenName = echo.HeaderAuthorization
	conf.Auth.AllowQueryToken = false
	t.Cleanup(func() { conf.Auth = previous })

	request := httptest.NewRequest("GET", "/api/dev_process/run_stream?token=query-token", nil)
	context := echo.New().NewContext(request, httptest.NewRecorder())

	if got := RequestToken(context); got != "" {
		t.Fatalf("RequestToken() with query tokens disabled = %q, want empty", got)
	}
	if got := requestToken(context, true); got != "query-token" {
		t.Fatalf("requestToken() with route-level query token enabled = %q, want query-token", got)
	}

	request.Header.Set(echo.HeaderAuthorization, "header-token")
	if got := requestToken(context, true); got != "header-token" {
		t.Fatalf("requestToken() should prefer the Authorization header, got %q", got)
	}
}
