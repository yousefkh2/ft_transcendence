package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Correction is one improvement from the AI review, stored in the flashcards table.
type Correction struct {
	Said        string
	Better      string
	Explanation string
}

// LobbySession returns the id, language and status ("waiting", "active", "completed") of a lobby.
func LobbySession(ctx context.Context, pool *pgxpool.Pool, code string) (sessionID, lang, status string, err error) {
	err = pool.QueryRow(ctx,
		`SELECT id, lang, status FROM game_sessions WHERE code = $1`,
		code,
	).Scan(&sessionID, &lang, &status)
	return sessionID, lang, status, err
}

// SaveCorrections stores the review of one player for one round, in one transaction.
func SaveCorrections(ctx context.Context, pool *pgxpool.Pool, userID, sessionID string, corrections []Correction) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, correction := range corrections {
		if _, err := tx.Exec(ctx,
			`INSERT INTO flashcards (user_id, session_id, original_phrase, corrected_phrase, explanation)
			 VALUES ($1, $2, $3, $4, $5)`,
			userID, sessionID, correction.Said, correction.Better, correction.Explanation,
		); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
