package handler

import (
	"errors"
	"net/http"

	"transcendence/backend/internal/db"
	"transcendence/backend/internal/hub"
	"transcendence/backend/internal/middleware"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

type LobbyHandler struct {
	DB *pgxpool.Pool
}

type RealtimeLobbyHandler struct {
	DB  *pgxpool.Pool
	Hub *hub.Hub
}

type createLobbyRequest struct {
	GameMode string `json:"gameMode"`
	Lang     string `json:"lang"`
}

type joinLobbyRequest struct {
	Lang string `json:"lang"`
}

const defaultGameMode = "apartment_setup"

func (h *LobbyHandler) HandleCreateLobby(c echo.Context) error {
	userID := middleware.UserID(c)

	var req createLobbyRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid json")
	}
	gameMode := req.GameMode
	if gameMode == "" {
		gameMode = defaultGameMode
	}

	lobby, err := db.CreateLobby(c.Request().Context(), h.DB, userID, gameMode, req.Lang)
	if err != nil {
		if errors.Is(err, db.ErrUnsupportedLang) {
			return echo.NewHTTPError(http.StatusBadRequest, "unsupported language")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	return c.JSON(http.StatusCreated, lobby)
}

func (h *LobbyHandler) HandleListLobbies(c echo.Context) error {
	lobbies, err := db.ListOpenLobbies(c.Request().Context(), h.DB)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	return c.JSON(http.StatusOK, lobbies)
}

func (h *LobbyHandler) HandleJoinLobby(c echo.Context) error {
	userID := middleware.UserID(c)
	code := c.Param("code")
	var req joinLobbyRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid json")
	}

	lobby, err := db.JoinLobby(c.Request().Context(), h.DB, code, userID, req.Lang)
	if err != nil {
		switch {
		case errors.Is(err, db.ErrLobbyNotFound):
			return echo.NewHTTPError(http.StatusNotFound, "lobby not found")
		case errors.Is(err, db.ErrLobbyNotJoinable):
			return echo.NewHTTPError(http.StatusConflict, "lobby is not joinable")
		case errors.Is(err, db.ErrLobbyFull):
			return echo.NewHTTPError(http.StatusConflict, "lobby is full")
		case errors.Is(err, db.ErrAlreadyJoined):
			return echo.NewHTTPError(http.StatusConflict, "already joined this lobby")
		case errors.Is(err, db.ErrLobbyLanguageMismatch):
			return echo.NewHTTPError(http.StatusConflict, "lobby language does not match your current language")
		case errors.Is(err, db.ErrUnsupportedLang):
			return echo.NewHTTPError(http.StatusBadRequest, "unsupported language")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
		}
	}
	return c.JSON(http.StatusOK, lobby)
}

func (h *RealtimeLobbyHandler) HandleCreateLobby(c echo.Context) error {
	userID := middleware.UserID(c)
	var req createLobbyRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid json")
	}
	if req.GameMode == "" {
		req.GameMode = defaultGameMode
	}
	lobby, err := db.CreateLobby(c.Request().Context(), h.DB, userID, req.GameMode, req.Lang)
	if err != nil {
		if errors.Is(err, db.ErrUnsupportedLang) {
			return echo.NewHTTPError(http.StatusBadRequest, "unsupported language")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}
	return c.JSON(http.StatusCreated, lobby)
}

func (h *RealtimeLobbyHandler) HandleJoinLobby(c echo.Context) error {
	userID := middleware.UserID(c)
	var req joinLobbyRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid json")
	}
	lobby, err := db.JoinLobby(c.Request().Context(), h.DB, c.Param("code"), userID, req.Lang)
	if err != nil {
		switch {
		case errors.Is(err, db.ErrLobbyNotFound):
			return echo.NewHTTPError(http.StatusNotFound, "lobby not found")
		case errors.Is(err, db.ErrLobbyNotJoinable):
			return echo.NewHTTPError(http.StatusConflict, "lobby is not joinable")
		case errors.Is(err, db.ErrLobbyFull):
			return echo.NewHTTPError(http.StatusConflict, "lobby is full")
		case errors.Is(err, db.ErrAlreadyJoined):
			return echo.NewHTTPError(http.StatusConflict, "already joined this lobby")
		case errors.Is(err, db.ErrLobbyLanguageMismatch):
			return echo.NewHTTPError(http.StatusConflict, "lobby language does not match your current language")
		case errors.Is(err, db.ErrUnsupportedLang):
			return echo.NewHTTPError(http.StatusBadRequest, "unsupported language")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
		}
	}
	if h.Hub != nil {
		h.Hub.PublishLobbyUpdate(c.Request().Context(), lobby.Code)
	}
	return c.JSON(http.StatusOK, lobby)
}

// HandleRejoin tells the game whether the user dropped out of a running round they can still go
// back to: 200 with the room code, role and seconds left, or 204 when there is none.
func (h *RealtimeLobbyHandler) HandleRejoin(c echo.Context) error {
	if h.Hub == nil {
		return c.NoContent(http.StatusNoContent)
	}
	info, ok := h.Hub.RejoinableMatch(middleware.UserID(c))
	if !ok {
		return c.NoContent(http.StatusNoContent)
	}
	return c.JSON(http.StatusOK, info)
}

type updateLobbyLanguageRequest struct {
	Lang string `json:"lang"`
}

func (h *LobbyHandler) HandleUpdateLobbyLanguage(c echo.Context) error {
	userID := middleware.UserID(c)
	code := c.Param("code")

	var req updateLobbyLanguageRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid json")
	}

	lobby, err := db.UpdateLobbyLanguage(c.Request().Context(), h.DB, code, userID, req.Lang)
	if err != nil {
		switch {
		case errors.Is(err, db.ErrLobbyNotFound):
			return echo.NewHTTPError(http.StatusNotFound, "lobby not found")
		case errors.Is(err, db.ErrNotHost):
			return echo.NewHTTPError(http.StatusForbidden, "only the host can change the language")
		case errors.Is(err, db.ErrUnsupportedLang):
			return echo.NewHTTPError(http.StatusBadRequest, "unsupported language")
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
		}
	}

	return c.JSON(http.StatusOK, lobby)
}

func (h *LobbyHandler) HandleLeaveLobby(c echo.Context) error {
	userID := middleware.UserID(c)
	code := c.Param("code")

	if err := db.LeaveLobby(c.Request().Context(), h.DB, code, userID); err != nil {
		if errors.Is(err, db.ErrLobbyNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "lobby not found")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "internal error")
	}

	return c.NoContent(http.StatusNoContent)
}
