package hub

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"transcendence/backend/internal/model"
)

// Live transcript of a round. Each browser transcribes its own microphone (Soniox) and sends every
// finished sentence here. The server shows it to both players and keeps it for the AI review.
//
//	server -> voice peers  round.started                    the round began: start transcribing
//	client -> server       voice.transcript {text}          one finished sentence of this player
//	server -> voice peers  voice.transcript {fromUser,text}
//	server -> voice peers  round.finished                   the round is saved: stop, ask for the review

const (
	maxTranscriptLineRunes = 500
	maxTranscriptLines     = 400
	// A finished transcript stays in memory this long, so both players can ask for their review.
	transcriptKeepTime = 30 * time.Minute
)

type TranscriptLine struct {
	UserID string
	Text   string
}

type roundTranscript struct {
	active bool // true while the round is running; lines are only accepted then
	lines  []TranscriptLine
}

// startTranscript begins an empty transcript for the lobby and tells both browsers to start
// transcribing. Called when the countdown reaches 0.
func (h *Hub) startTranscript(code string) {
	h.mu.Lock()
	if h.transcripts == nil {
		h.transcripts = make(map[string]*roundTranscript)
	}
	h.transcripts[code] = &roundTranscript{active: true}
	peers := h.voicePeersLocked(code)
	h.mu.Unlock()

	h.sendToVoicePeers(peers, model.ServerMessage{Type: "round.started", RoomCode: code, Message: "round started"})
}

// addTranscriptLine stores one sentence of a player and forwards it to everyone in the voice chat,
// including the speaker, so both screens show the same conversation in the same order.
func (h *Hub) addTranscriptLine(ctx context.Context, peer *Player, code, text string) {
	text = strings.TrimSpace(text)
	if code == "" || text == "" {
		return
	}
	if utf8.RuneCountInString(text) > maxTranscriptLineRunes {
		_ = peer.send(ctx, model.ServerMessage{Type: "error", Message: "transcript line too long"})
		return
	}

	h.mu.Lock()
	transcript := h.transcripts[code]
	if transcript == nil || !transcript.active || h.voicePeers[code][peer.id] != peer ||
		len(transcript.lines) >= maxTranscriptLines {
		h.mu.Unlock()
		return
	}
	transcript.lines = append(transcript.lines, TranscriptLine{UserID: peer.id, Text: text})
	peers := h.voicePeersLocked(code)
	h.mu.Unlock()

	h.sendToVoicePeers(peers, model.ServerMessage{Type: "voice.transcript", RoomCode: code, FromUser: peer.id, Text: text, Message: "transcript line"})
}

// endTranscript closes the transcript once the round is saved and tells both browsers to stop
// transcribing and to ask for their review.
func (h *Hub) endTranscript(code string) {
	h.mu.Lock()
	transcript := h.transcripts[code]
	if transcript == nil || !transcript.active {
		h.mu.Unlock()
		return
	}
	transcript.active = false
	peers := h.voicePeersLocked(code)
	h.mu.Unlock()

	h.sendToVoicePeers(peers, model.ServerMessage{Type: "round.finished", RoomCode: code, Message: "round finished"})

	time.AfterFunc(transcriptKeepTime, func() {
		h.mu.Lock()
		delete(h.transcripts, code)
		h.mu.Unlock()
	})
}

// FinishedTranscript returns a copy of a finished round's transcript. ok is false while the round
// is still running or when there is no transcript (any more).
func (h *Hub) FinishedTranscript(code string) (lines []TranscriptLine, ok bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	transcript := h.transcripts[code]
	if transcript == nil || transcript.active {
		return nil, false
	}
	return append([]TranscriptLine(nil), transcript.lines...), true
}

func (h *Hub) voicePeersLocked(code string) []*Player {
	peers := make([]*Player, 0, len(h.voicePeers[code]))
	for _, peer := range h.voicePeers[code] {
		peers = append(peers, peer)
	}
	return peers
}

func (h *Hub) sendToVoicePeers(peers []*Player, message model.ServerMessage) {
	for _, peer := range peers {
		_ = peer.send(context.Background(), message)
	}
}
