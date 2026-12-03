package hub

import (
	"testing"
	"time"

	"transcendence/backend/internal/game"
)

// Internal tests for the round clock pause while a player is away (pauseRoundLocked and
// resumeRoundLocked). The pause is moved into the past instead of sleeping, so they run instantly.

func newRunningRoom(left time.Duration) *Room {
	now := time.Now()
	return &Room{
		code:          "PAUSE",
		players:       make(map[string]*Player),
		startedAt:     now.Add(-(game.RoundDuration - left)),
		roundDeadline: now.Add(left),
		endTimer:      time.NewTimer(time.Hour),
	}
}

func TestRoundPause_ClockStandsStill(t *testing.T) {
	h := NewHubWithOrigins([]string{"*"}, nil)
	room := newRunningRoom(2 * time.Minute)

	h.pauseRoundLocked(room)
	if room.pausedAt.IsZero() {
		t.Fatal("expected the round to be paused")
	}
	if room.endTimer.Stop() {
		t.Fatal("expected the end timer to be stopped by the pause")
	}

	// Ten seconds of pause: the round must still have its two minutes, and must not expire even
	// though the old deadline is long gone.
	room.pausedAt = room.pausedAt.Add(-10 * time.Second)
	room.roundDeadline = time.Now().Add(-time.Minute)
	if got := roomRemainingSeconds(room); got < 119 || got > 120 {
		t.Fatalf("expected about 120 seconds left during the pause, got %d", got)
	}
	if roomExpired(room) {
		t.Fatal("a paused round must not expire")
	}
}

func TestRoundPause_ResumeContinuesWhereItStopped(t *testing.T) {
	h := NewHubWithOrigins([]string{"*"}, nil)
	room := newRunningRoom(2 * time.Minute)
	startedBefore := room.startedAt

	h.pauseRoundLocked(room)
	room.pausedAt = room.pausedAt.Add(-10 * time.Second) // paused for ten seconds
	h.resumeRoundLocked(room)
	defer room.endTimer.Stop()

	if !room.pausedAt.IsZero() {
		t.Fatal("expected the round to run again")
	}
	if got := roomRemainingSeconds(room); got < 119 || got > 120 {
		t.Fatalf("expected the two minutes left before the pause, got %d", got)
	}
	// The pause is not playing time: the start moved by it, so XP and history ignore it.
	if shift := room.startedAt.Sub(startedBefore); shift < 10*time.Second || shift > 11*time.Second {
		t.Fatalf("expected the start to move by the ten-second pause, moved by %s", shift)
	}
}

func TestRoundPause_NotBeforeTheRoundStarts(t *testing.T) {
	h := NewHubWithOrigins([]string{"*"}, nil)
	room := &Room{code: "WAIT", players: make(map[string]*Player)}

	h.pauseRoundLocked(room)
	if !room.pausedAt.IsZero() {
		t.Fatal("a round that has not started has no clock to pause")
	}
}

func TestRoundPause_FinishedRoundStaysFinished(t *testing.T) {
	h := NewHubWithOrigins([]string{"*"}, nil)
	room := newRunningRoom(time.Minute)

	h.pauseRoundLocked(room)
	room.finished = true
	h.resumeRoundLocked(room)

	if room.endTimer.Stop() {
		t.Fatal("a finished round must not get a new end timer")
	}
}
