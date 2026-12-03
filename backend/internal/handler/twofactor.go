package handler

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"net/http"
	"strings"
	"sync"
	"time"

	"transcendence/backend/internal/middleware"

	"github.com/labstack/echo/v4"
	"github.com/pquerna/otp/totp"
)

// After 5 wrong codes the account waits 15 minutes.
var totpFails = struct {
	sync.Mutex
	m map[string]totpFail
}{m: map[string]totpFail{}}

type totpFail struct {
	n  int
	at time.Time
}

const (
	maxTOTPFails = 5
	totpLockout  = 15 * time.Minute
)

func checkTOTP(userID, secret, code string) error {
	totpFails.Lock()
	defer totpFails.Unlock()
	f := totpFails.m[userID]
	if time.Since(f.at) >= totpLockout {
		f = totpFail{}
	}
	if f.n >= maxTOTPFails {
		return echo.NewHTTPError(http.StatusTooManyRequests, "too many attempts")
	}
	if totp.Validate(strings.TrimSpace(code), secret) {
		delete(totpFails.m, userID)
		return nil
	}
	totpFails.m[userID] = totpFail{n: f.n + 1, at: time.Now()}
	return echo.NewHTTPError(http.StatusUnauthorized, "invalid two-factor code")
}

// HandleNewTOTPSecret returns a fresh secret and its QR code for an authenticator app.
// Will only be applied when the code is correct!
func (h *AuthHandler) HandleNewTOTPSecret(c echo.Context) error {
	var username string
	if err := h.DB.QueryRow(c.Request().Context(),
		`SELECT username FROM users WHERE id = $1`, middleware.UserID(c)).Scan(&username); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	key, err := totp.Generate(totp.GenerateOpts{Issuer: "LingoDash", AccountName: username})
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	img, err := key.Image(200, 200)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	return c.JSON(http.StatusOK, map[string]string{
		"secret": key.Secret(),
		"qr":     "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()),
	})
}

type totpRequest struct {
	Secret string `json:"secret"`
	Code   string `json:"code"`
}

func (h *AuthHandler) HandleEnableTOTP(c echo.Context) error {
	var req totpRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid json")
	}
	if !totp.Validate(strings.TrimSpace(req.Code), req.Secret) {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid two-factor code")
	}
	_, err := h.DB.Exec(c.Request().Context(),
		`UPDATE users SET totp_secret = $1 WHERE id = $2`, req.Secret, middleware.UserID(c))
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	return c.NoContent(http.StatusNoContent)
}

// HandleDisableTOTP needs a current code, so a stolen session alone can't turn it off.
func (h *AuthHandler) HandleDisableTOTP(c echo.Context) error {
	var req totpRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid json")
	}
	userID := middleware.UserID(c)
	var secret *string
	if err := h.DB.QueryRow(c.Request().Context(),
		`SELECT totp_secret FROM users WHERE id = $1`, userID).Scan(&secret); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	if secret == nil {
		return c.NoContent(http.StatusNoContent)
	}
	if err := checkTOTP(userID, *secret, req.Code); err != nil {
		return err
	}
	if _, err := h.DB.Exec(c.Request().Context(),
		`UPDATE users SET totp_secret = NULL WHERE id = $1`, userID); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	return c.NoContent(http.StatusNoContent)
}
