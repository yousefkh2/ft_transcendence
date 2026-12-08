package handler

import (
	"errors"
	"sync"
	"time"
)

// ReviewLimiter limits what costs us money (OpenAI reviews, Soniox sessions) per player.
// It lives in memory: a restart forgets it, which is fine for a limit per hour.
type ReviewLimiter struct {
	mu              sync.Mutex
	ReviewsPerHour  int
	SessionsPerHour int
	reviewed        map[string]time.Time   // "userID/code" -> when the review was given
	reviewTimes     map[string][]time.Time // userID -> times of recent reviews
	sessionTimes    map[string][]time.Time // userID -> times of recent transcription sessions
	now             func() time.Time       // tests replace it
}

func NewReviewLimiter() *ReviewLimiter {
	return &ReviewLimiter{
		ReviewsPerHour:  10,
		SessionsPerHour: 20,
		reviewed:        make(map[string]time.Time),
		reviewTimes:     make(map[string][]time.Time),
		sessionTimes:    make(map[string][]time.Time),
		now:             time.Now,
	}
}

var (
	ErrAlreadyReviewed = errors.New("this round was already reviewed")
	ErrTooManyReviews  = errors.New("too many reviews, try again later")
)

// AllowReview reserves the review of one round for one player.
func (l *ReviewLimiter) AllowReview(userID, code string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	// After an hour the round's transcript (kept 30 minutes) is gone, so it cannot be reviewed again.
	for key, at := range l.reviewed {
		if now.Sub(at) >= time.Hour {
			delete(l.reviewed, key)
		}
	}
	key := userID + "/" + code
	if _, done := l.reviewed[key]; done {
		return ErrAlreadyReviewed
	}
	if !l.allowLocked(l.reviewTimes, userID, l.ReviewsPerHour) {
		return ErrTooManyReviews
	}
	l.reviewed[key] = now
	return nil
}

func (l *ReviewLimiter) AllowSession(userID string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.allowLocked(l.sessionTimes, userID, l.SessionsPerHour)
}

// allowLocked is a sliding window: it drops the times older than one hour, then allows the call
// if fewer than limit are left, and records it.
func (l *ReviewLimiter) allowLocked(times map[string][]time.Time, userID string, limit int) bool {
	now := l.now()
	recent := times[userID][:0]
	for _, at := range times[userID] {
		if now.Sub(at) < time.Hour {
			recent = append(recent, at)
		}
	}
	if len(recent) >= limit {
		times[userID] = recent
		return false
	}
	times[userID] = append(recent, now)
	return true
}
