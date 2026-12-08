package handler

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"transcendence/backend/internal/db"
	"transcendence/backend/internal/hub"
	"transcendence/backend/internal/middleware"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
)

// POST /api/lobbies/:code/review: after the round, the AI's corrections for the caller.

const openAIBaseURL = "https://api.openai.com/v1"

var languageNames = map[string]string{
	"en": "English",
	"de": "German",
	"pl": "Polish",
	"tr": "Turkish",
}

type SpeechHandler struct {
	DB      *pgxpool.Pool
	Hub     *hub.Hub
	Limiter *ReviewLimiter
}

func openAIKey() string {
	return Getenv("OPENAI_API_KEY", "")
}

// lobbyMember loads the lobby and checks that the logged-in user played in it.
func (h *SpeechHandler) lobbyMember(c echo.Context) (sessionID, lang, status string, players []db.LobbyPlayer, err error) {
	code := strings.ToUpper(strings.TrimSpace(c.Param("code")))
	ctx := c.Request().Context()

	sessionID, lang, status, err = db.LobbySession(ctx, h.DB, code)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", "", nil, echo.NewHTTPError(http.StatusNotFound, "lobby not found")
	}
	if err != nil {
		return "", "", "", nil, echo.NewHTTPError(http.StatusInternalServerError, "failed to load lobby")
	}
	players, err = db.ListLobbyPlayers(ctx, h.DB, code)
	if err != nil {
		return "", "", "", nil, echo.NewHTTPError(http.StatusInternalServerError, "failed to load lobby")
	}
	userID := middleware.UserID(c)
	for _, player := range players {
		if player.UserID == userID {
			return sessionID, lang, status, players, nil
		}
	}
	return "", "", "", nil, echo.NewHTTPError(http.StatusForbidden, "you are not in this lobby")
}

// HandleReview streams the corrections as plain text, one per line:
//
//	what was said ||| better version ||| short explanation
//
// or the single line NONE.
func (h *SpeechHandler) HandleReview(c echo.Context) error {
	apiKey := openAIKey()
	if apiKey == "" {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "AI review is not configured")
	}
	sessionID, lang, _, players, err := h.lobbyMember(c)
	if err != nil {
		return err
	}
	code := strings.ToUpper(strings.TrimSpace(c.Param("code")))
	userID := middleware.UserID(c)

	transcript, ok := h.Hub.FinishedTranscript(code)
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "no finished round to review")
	}
	if err := h.Limiter.AllowReview(userID, code); err != nil {
		return echo.NewHTTPError(http.StatusTooManyRequests, err.Error())
	}

	spoke := false
	for _, line := range transcript {
		if line.UserID == userID {
			spoke = true
			break
		}
	}
	c.Response().Header().Set(echo.HeaderContentType, "text/plain; charset=utf-8")
	c.Response().Header().Set("Cache-Control", "no-cache")
	// Tells nginx to pass every chunk on at once instead of collecting the whole answer.
	c.Response().Header().Set("X-Accel-Buffering", "no")
	if !spoke {
		c.Response().WriteHeader(http.StatusOK)
		_, _ = c.Response().Write([]byte("NONE\n"))
		return nil
	}

	prompt := buildReviewPrompt(transcript, players, userID, lang)
	ctx, cancel := context.WithTimeout(c.Request().Context(), 60*time.Second)
	defer cancel()

	stream, err := openChatStream(ctx, apiKey, prompt)
	if err != nil {
		log.Printf("openai review request failed: %v", err)
		return echo.NewHTTPError(http.StatusBadGateway, "AI review failed")
	}
	defer stream.Close()

	c.Response().WriteHeader(http.StatusOK)
	var full strings.Builder
	err = readChatStream(stream, func(text string) error {
		full.WriteString(text)
		if _, err := c.Response().Write([]byte(text)); err != nil {
			return err
		}
		c.Response().Flush()
		return nil
	})
	if err != nil {
		// The 200 is already sent, so the browser only sees the stream end early.
		log.Printf("openai review stream failed: %v", err)
		return nil
	}

	corrections := ParseCorrections(full.String())
	log.Printf("review for user %s in lobby %s: %d corrections", userID, code, len(corrections))
	if len(corrections) > 0 {
		if err := db.SaveCorrections(context.Background(), h.DB, userID, sessionID, corrections); err != nil {
			log.Printf("failed to save corrections for user %s: %v", userID, err)
		}
	}
	return nil
}

func buildReviewPrompt(transcript []hub.TranscriptLine, players []db.LobbyPlayer, userID, lang string) []map[string]string {
	language := languageNames[lang]
	if language == "" {
		language = "English"
	}
	names := map[string]string{}
	roles := map[string]string{}
	for _, player := range players {
		names[player.UserID] = player.Username
		roles[player.UserID] = strings.ReplaceAll(player.Role, "_", " ")
	}

	var conversation strings.Builder
	for _, line := range transcript {
		fmt.Fprintf(&conversation, "%s (%s): %s\n", names[line.UserID], roles[line.UserID], line.Text)
	}

	system := fmt.Sprintf(`You are a friendly %[1]s teacher. Two learners of %[1]s just played a cooperative game by voice:
"mission control" reads a description of the target room and explains it,
"on site" moves the furniture until the room matches.

You get their conversation. It comes from speech recognition, so ignore small recognition glitches.

Review ONLY the lines of the player called %[2]q. Pick at most 3 of their most useful mistakes
(grammar, wrong word, unnatural phrasing). If they used another language instead of %[1]s, give the %[1]s phrase they needed.
Do not correct things that are already correct.

Answer with nothing but one line per correction (no numbers, no bullets), in exactly this format:
what they said ||| the corrected %[1]s version ||| a short explanation in English (max 20 words)

If there is nothing worth correcting, answer with exactly: NONE`, language, names[userID])

	return []map[string]string{
		{"role": "system", "content": system},
		{"role": "user", "content": conversation.String()},
	}
}

func openChatStream(ctx context.Context, apiKey string, messages []map[string]string) (io.ReadCloser, error) {
	body, _ := json.Marshal(map[string]any{
		"model":       Getenv("OPENAI_REVIEW_MODEL", "gpt-4o-mini"),
		"messages":    messages,
		"stream":      true,
		"temperature": 0.2,
		"max_tokens":  400,
	})
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, openAIBaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+apiKey)
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode >= http.StatusBadRequest {
		detail, _ := io.ReadAll(io.LimitReader(response.Body, 4<<10))
		response.Body.Close()
		return nil, fmt.Errorf("status %d: %s", response.StatusCode, strings.TrimSpace(string(detail)))
	}
	return response.Body, nil
}

// readChatStream reads OpenAI's server-sent events ("data: {...}" lines, ending with
// "data: [DONE]") and calls onText with every new piece of the answer.
func readChatStream(stream io.Reader, onText func(string) error) error {
	scanner := bufio.NewScanner(stream)
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			return nil
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			return err
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content == "" {
				continue
			}
			if err := onText(choice.Delta.Content); err != nil {
				return err
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return errors.New("stream ended without [DONE]")
}

// listMarker is a "1." or "-" the model sometimes puts in front of a line, although it was asked not to.
var listMarker = regexp.MustCompile(`^\s*(\d+[.)]|[-*•])\s+`)

// ParseCorrections skips lines in the wrong format and keeps at most 3.
func ParseCorrections(answer string) []db.Correction {
	corrections := []db.Correction{}
	for _, line := range strings.Split(answer, "\n") {
		parts := strings.Split(listMarker.ReplaceAllString(line, ""), "|||")
		if len(parts) != 3 {
			continue
		}
		correction := db.Correction{
			Said:        strings.TrimSpace(parts[0]),
			Better:      strings.TrimSpace(parts[1]),
			Explanation: strings.TrimSpace(parts[2]),
		}
		if correction.Said == "" || correction.Better == "" {
			continue
		}
		corrections = append(corrections, correction)
		if len(corrections) == 3 {
			break
		}
	}
	return corrections
}
