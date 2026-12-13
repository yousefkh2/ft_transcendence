package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"transcendence/backend/internal/middleware"

	"github.com/labstack/echo/v4"
)

// POST /api/lobbies/:code/transcription-session
// The browser gets a temporary Soniox key: the real one (SONIOX_API_KEY) stays on the server.

const sonioxBaseURL = "https://api.soniox.com/v1"

func sonioxKey() string {
	return Getenv("SONIOX_API_KEY", "")
}

func transcriptionConfig(lang string) map[string]any {
	return map[string]any{
		"model":        Getenv("SONIOX_MODEL", "stt-rt-v6"),
		"audio_format": "auto",
		// A hint, not a rule: words in another language are still written down as spoken.
		"language_hints":                 []string{lang},
		"enable_language_identification": true,
		"enable_endpoint_detection":      true,
		"context": map[string]any{
			"general": []map[string]string{
				{"key": "speakers", "value": "language learners, not native speakers"},
				{"key": "style", "value": "verbatim, with their grammar mistakes and wrong articles"},
			},
			"text": "Two learners talk while playing a game. They often use the wrong article, " +
				"verb form or word order, for example \"der Lampe\", \"das Tisch\", \"die Lampe sind\". " +
				"Write what they say, not the correct form.",
		},
	}
}

// Without both keys (Soniox for the transcript, OpenAI for the corrections) the feature is off.
// That is a 200, not an error, because the browser logs every failed request in the console.
func (h *SpeechHandler) HandleTranscriptionSession(c echo.Context) error {
	apiKey := sonioxKey()
	if apiKey == "" || openAIKey() == "" {
		return c.JSON(http.StatusOK, map[string]any{"enabled": false})
	}
	_, lang, status, _, err := h.lobbyMember(c)
	if err != nil {
		return err
	}
	if status == "completed" {
		return echo.NewHTTPError(http.StatusConflict, "this round is already over")
	}
	if !h.Limiter.AllowSession(middleware.UserID(c)) {
		return echo.NewHTTPError(http.StatusTooManyRequests, "too many requests, try again later")
	}

	body, _ := json.Marshal(map[string]any{
		"usage_type":                   "transcribe_websocket",
		"expires_in_seconds":           60,
		"single_use":                   true,
		"max_session_duration_seconds": 600,
	})

	ctx, cancel := context.WithTimeout(c.Request().Context(), 10*time.Second)
	defer cancel()
	request, _ := http.NewRequestWithContext(ctx, http.MethodPost, sonioxBaseURL+"/auth/temporary-api-key", bytes.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+apiKey)
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		log.Printf("soniox temporary key request failed: %v", err)
		return echo.NewHTTPError(http.StatusBadGateway, "transcription service unreachable")
	}
	defer response.Body.Close()
	responseBody, _ := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if response.StatusCode >= http.StatusBadRequest {
		log.Printf("soniox temporary key failed with status %d: %s", response.StatusCode, strings.TrimSpace(string(responseBody)))
		return echo.NewHTTPError(http.StatusBadGateway, "transcription service failed")
	}

	var temporary struct {
		APIKey string `json:"api_key"`
	}
	if err := json.Unmarshal(responseBody, &temporary); err != nil || temporary.APIKey == "" {
		return echo.NewHTTPError(http.StatusBadGateway, "transcription service failed")
	}
	return c.JSON(http.StatusOK, map[string]any{
		"enabled": true,
		"apiKey":  temporary.APIKey,
		"config":  transcriptionConfig(lang),
	})
}
