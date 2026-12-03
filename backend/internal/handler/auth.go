package handler

import (
	"errors"
	"net/http"
	"strings"

	"transcendence/backend/internal/auth"
	"transcendence/backend/internal/db"
	"transcendence/backend/internal/validate"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	DB *pgxpool.Pool
}

type registerRequest struct {
	Username         string `json:"username"`
	Email            string `json:"email"`
	Password         string `json:"password"`
	LearningLanguage string `json:"learningLanguage"`
}

func (h *AuthHandler) HandleRegister(c echo.Context) error {
	var req registerRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid json")
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)
	if msg := validate.FirstError(
		validate.Username(req.Username),
		validate.Email(req.Email),
		validate.NewPassword(req.Password),
	); msg != "" {
		return echo.NewHTTPError(http.StatusBadRequest, msg)
	}
	if req.LearningLanguage == "" {
		req.LearningLanguage = defaultLearningLanguage
	}
	if !db.SupportedLobbyLangs[req.LearningLanguage] {
		return echo.NewHTTPError(http.StatusBadRequest, unsupportedLanguageMsg)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	var userID string
	err = h.DB.QueryRow(c.Request().Context(),
		`INSERT INTO users (username, email, password_hash, learning_lang)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		req.Username, req.Email, string(hash), req.LearningLanguage,
	).Scan(&userID)

	if err != nil {
		if msg := uniqueViolationMessage(err); msg != "" {
			return echo.NewHTTPError(http.StatusConflict, msg)
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	return c.JSON(http.StatusCreated, map[string]string{"id": userID})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Code     string `json:"code"`
}

func (h *AuthHandler) checkLogin(c echo.Context) (userID, username string, err error) {
	var req loginRequest
	if err := c.Bind(&req); err != nil {
		return "", "", echo.NewHTTPError(http.StatusBadRequest, "invalid json")
	}

	req.Email = strings.TrimSpace(req.Email)
	if req.Email == "" || req.Password == "" {
		return "", "", echo.NewHTTPError(http.StatusBadRequest, "email and password are required")
	}

	var passwordHash string
	var totpSecret *string
	err = h.DB.QueryRow(c.Request().Context(),
		`SELECT id, username, password_hash, totp_secret FROM users WHERE LOWER(email) = LOWER($1)`,
		req.Email,
	).Scan(&userID, &username, &passwordHash, &totpSecret)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
		}
		return "", "", echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		return "", "", echo.NewHTTPError(http.StatusUnauthorized, "invalid credentials")
	}

	if totpSecret != nil {
		if req.Code == "" {
			return "", "", echo.NewHTTPError(http.StatusUnauthorized, "two-factor code required")
		}
		if err := checkTOTP(userID, *totpSecret, req.Code); err != nil {
			return "", "", err
		}
	}
	return userID, username, nil
}

func (h *AuthHandler) HandleLogin(c echo.Context) error {
	userID, _, err := h.checkLogin(c)
	if err != nil {
		return err
	}
	token, err := auth.CreateJWT(userID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
	return c.JSON(http.StatusOK, map[string]string{"token": token})
}

func (h *AuthHandler) HandleRealtimeLogin(c echo.Context) error {
	userID, username, err := h.checkLogin(c)
	if err != nil {
		return err
	}
	token, err := auth.CreateJWT(userID)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}
	return c.JSON(http.StatusOK, map[string]string{"token": token, "username": username})
}
