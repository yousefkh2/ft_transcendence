package middleware

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

// SoftErrorsHeader is sent by the website with every API request (frontend/src/api/client.ts).
const SoftErrorsHeader = "X-Soft-Errors"

// ErrorStatusHeader carries the real status code of a soft error.
const ErrorStatusHeader = "X-Error-Status"

// ErrorHandler answers client errors (4xx) of the website with 200 + the real code in
// X-Error-Status, and the usual {"message": ...} body.
//
// Why: Chrome prints every 4xx response of fetch() as a red line in the console (for example
// "401 Unauthorized" for a wrong password), and the subject requires a console without errors.
// The website reads X-Error-Status and handles the error exactly as before.
// Other clients (scripts, curl, the Godot game, tests) do not send X-Soft-Errors and still get
// the normal status codes. Server errors (5xx) are never hidden.
func ErrorHandler(e *echo.Echo) echo.HTTPErrorHandler {
	return func(err error, c echo.Context) {
		if c.Response().Committed || c.Request().Header.Get(SoftErrorsHeader) != "1" {
			e.DefaultHTTPErrorHandler(err, c)
			return
		}

		code := http.StatusInternalServerError
		var message any = http.StatusText(code)
		if he, ok := err.(*echo.HTTPError); ok {
			code = he.Code
			message = he.Message
		}
		if code < 400 || code >= 500 {
			e.DefaultHTTPErrorHandler(err, c)
			return
		}

		c.Response().Header().Set(ErrorStatusHeader, strconv.Itoa(code))
		if c.Request().Method == http.MethodHead {
			_ = c.NoContent(http.StatusOK)
			return
		}
		_ = c.JSON(http.StatusOK, map[string]any{"message": message})
	}
}
