package hub

import (
	"sync"
	"testing"
	"time"
)

// Internal tests for the lobby start lifecycle. The countdown and the abandon timer only touch
// the hub's own maps (the lobby updates need a database and are skipped without one).

type abandoned struct {
	mu    sync.Mutex
	codes []string
}

func (a *abandoned) record(code string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.codes = append(a.codes, code)
	return nil
}

func (a *abandoned) get() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.codes...)
}

func newLobbyTestHub(joinTimeout time.Duration) (*Hub, *abandoned) {
	h := NewHubWithOrigins([]string{"*"}, nil)
	h.gameJoinTimeout = joinTimeout
	a := &abandoned{}
	h.AbandonMatch = a.record
	return h, a
}

func (h *Hub) state(code string) (starting, started bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.lobbyStarting[code], h.lobbyStarted[code]
}

func TestCountdown_AbortedWhenSomeoneUnreadies(t *testing.T) {
	h, _ := newLobbyTestHub(time.Hour)
	h.lobbyReady["ABORT"] = map[string]bool{"alice": true}
	h.lobbyStarting["ABORT"] = true

	h.startLobbyCountdown("ABORT")

	if starting, started := h.state("ABORT"); starting || started {
		t.Fatalf("expected no countdown and no started match, got starting=%v started=%v", starting, started)
	}
	if _, ok := h.lobbyStarting["ABORT"]; ok {
		t.Fatalf("lobbyStarting entry should be deleted, not kept as false")
	}
}

func TestCountdown_StartedMatchThatNobodyJoinsIsAbandoned(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the full 5 second countdown")
	}
	h, abandon := newLobbyTestHub(50 * time.Millisecond)
	h.lobbyReady["GHOST"] = map[string]bool{"alice": true, "bob": true}
	h.lobbyStarting["GHOST"] = true

	h.startLobbyCountdown("GHOST")

	// Right after lobby.started: players are switching to the game, so leaving the lobby
	// socket must not remove them (lobbyStarted), and the countdown flag is gone.
	if starting, started := h.state("GHOST"); starting || !started {
		t.Fatalf("after start: starting=%v started=%v, want false/true", starting, started)
	}

	time.Sleep(200 * time.Millisecond)
	if got := abandon.get(); len(got) != 1 || got[0] != "GHOST" {
		t.Fatalf("expected the lobby to be abandoned once, got %v", got)
	}
	if _, started := h.state("GHOST"); started {
		t.Fatalf("lobbyStarted should be cleared after abandoning")
	}
}

func TestAbandon_SkipsMatchThatIsRunning(t *testing.T) {
	h, abandon := newLobbyTestHub(time.Hour)
	h.lobbyStarted["PLAYING"] = true
	h.rooms["PLAYING"] = &Room{code: "PLAYING", players: map[string]*Player{}, startedAt: time.Now()}

	h.abandonIfNotJoined("PLAYING")

	if got := abandon.get(); len(got) != 0 {
		t.Fatalf("a running match must not be abandoned, got %v", got)
	}
	if _, started := h.state("PLAYING"); !started {
		t.Fatalf("lobbyStarted must stay until the round is saved")
	}
}

func TestAbandon_RemovesHalfJoinedRoom(t *testing.T) {
	h, abandon := newLobbyTestHub(time.Hour)
	h.lobbyStarted["HALF"] = true
	// Only one player reached the room, so the round never started.
	h.rooms["HALF"] = &Room{code: "HALF", players: map[string]*Player{}}

	h.abandonIfNotJoined("HALF")

	if got := abandon.get(); len(got) != 1 || got[0] != "HALF" {
		t.Fatalf("expected HALF to be abandoned, got %v", got)
	}
	h.mu.Lock()
	_, roomLeft := h.rooms["HALF"]
	h.mu.Unlock()
	if roomLeft {
		t.Fatalf("the half-joined room should be removed")
	}
}

func TestFinishRoom_ClearsStartedMarker(t *testing.T) {
	h, _ := newLobbyTestHub(time.Hour)
	h.lobbyStarted["DONE"] = true
	room := &Room{code: "DONE", players: map[string]*Player{}, startedAt: time.Now()}

	h.finishRoom(room, "solved")

	if _, started := h.state("DONE"); started {
		t.Fatalf("lobbyStarted should be cleared when the round is saved")
	}
}
