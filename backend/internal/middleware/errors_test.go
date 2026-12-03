package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func newErrorServer() *echo.Echo {
	e := echo.New()
	e.HTTPErrorHandler = ErrorHandler(e)
	e.POST("/login", func(c echo.Context) error {
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
	})
	e.GET("/boom", func(c echo.Context) error {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	})
	return e
}

func serve(e *echo.Echo, method, path string, soft bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if soft {
		req.Header.Set(SoftErrorsHeader, "1")
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestErrorHandler_SoftClientError(t *testing.T) {
	rec := serve(newErrorServer(), http.MethodPost, "/login", true)
	if rec.Code != http.StatusOK || rec.Header().Get(ErrorStatusHeader) != "401" {
		t.Fatalf("got %d with %s=%q", rec.Code, ErrorStatusHeader, rec.Header().Get(ErrorStatusHeader))
	}
	if !strings.Contains(rec.Body.String(), `"message":"invalid credentials"`) {
		t.Fatalf("unexpected body %s", rec.Body.String())
	}
}

func TestErrorHandler_UnknownRouteIsSoftToo(t *testing.T) {
	rec := serve(newErrorServer(), http.MethodGet, "/nope", true)
	if rec.Code != http.StatusOK || rec.Header().Get(ErrorStatusHeader) != "404" {
		t.Fatalf("got %d with %s=%q", rec.Code, ErrorStatusHeader, rec.Header().Get(ErrorStatusHeader))
	}
}

func TestErrorHandler_WithoutHeaderKeepsRealStatus(t *testing.T) {
	rec := serve(newErrorServer(), http.MethodPost, "/login", false)
	if rec.Code != http.StatusUnauthorized || rec.Header().Get(ErrorStatusHeader) != "" {
		t.Fatalf("got %d with %s=%q", rec.Code, ErrorStatusHeader, rec.Header().Get(ErrorStatusHeader))
	}
}

func TestErrorHandler_ServerErrorsAreNeverHidden(t *testing.T) {
	rec := serve(newErrorServer(), http.MethodGet, "/boom", true)
	if rec.Code != http.StatusInternalServerError || rec.Header().Get(ErrorStatusHeader) != "" {
		t.Fatalf("got %d with %s=%q", rec.Code, ErrorStatusHeader, rec.Header().Get(ErrorStatusHeader))
	}
}
