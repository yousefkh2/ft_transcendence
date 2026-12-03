package db_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"transcendence/backend/internal/db"
)

// lobbyWithCode creates a two-player lobby with a join code and the given status.
func lobbyWithCode(t *testing.T, pool *pgxpool.Pool, status string) (code, hostID, guestID string) {
	t.Helper()
	hostID, _ = createUser(t, pool)
	guestID, _ = createUser(t, pool)
	code = fmt.Sprintf("T%07d", time.Now().UnixNano()%10_000_000)
	sessionID := hostedRound(t, pool, hostID, guestID, status)
	if _, err := pool.Exec(context.Background(), `UPDATE game_sessions SET code = $1 WHERE id = $2`, code, sessionID); err != nil {
		t.Fatalf("set code: %v", err)
	}
	return code, hostID, guestID
}

func countParticipants(t *testing.T, pool *pgxpool.Pool, code string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT COUNT(*) FROM session_participants sp JOIN game_sessions gs ON gs.id = sp.session_id WHERE gs.code = $1`,
		code,
	).Scan(&n); err != nil {
		t.Fatalf("count participants: %v", err)
	}
	return n
}

// A late disconnect or leave after a finished round must not change the match history.
func TestFinishedRoundKeepsItsPlayers(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	code, hostID, guestID := lobbyWithCode(t, pool, "completed")

	if err := db.RemoveDisconnectedParticipant(ctx, pool, code, guestID); err != db.ErrLobbyNotFound {
		t.Fatalf("RemoveDisconnectedParticipant on a finished round: got %v, want ErrLobbyNotFound", err)
	}
	if err := db.LeaveLobby(ctx, pool, code, hostID); err != db.ErrLobbyNotFound {
		t.Fatalf("LeaveLobby on a finished round: got %v, want ErrLobbyNotFound", err)
	}
	if err := db.AbandonLobby(ctx, pool, code); err != nil {
		t.Fatalf("AbandonLobby: %v", err)
	}
	if n := countParticipants(t, pool, code); n != 2 {
		t.Fatalf("expected the finished round to keep 2 players, got %d", n)
	}
}

// A started match that never began is deleted completely.
func TestAbandonLobby_DeletesUnfinishedLobby(t *testing.T) {
	pool := testPool(t)
	code, _, _ := lobbyWithCode(t, pool, "active")

	if err := db.AbandonLobby(context.Background(), pool, code); err != nil {
		t.Fatalf("AbandonLobby: %v", err)
	}
	var exists bool
	if err := pool.QueryRow(context.Background(),
		`SELECT EXISTS (SELECT 1 FROM game_sessions WHERE code = $1)`, code,
	).Scan(&exists); err != nil {
		t.Fatalf("check lobby: %v", err)
	}
	if exists {
		t.Fatalf("expected the abandoned lobby to be deleted")
	}
}
