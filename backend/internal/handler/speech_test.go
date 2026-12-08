package handler

import (
	"strings"
	"testing"
	"time"
)

func TestParseCorrections(t *testing.T) {
	answer := "Die Lampe ist links von Sofa ||| Die Lampe ist links vom Sofa ||| \"von dem\" becomes \"vom\"\n" +
		"not a correction line\n" +
		" ||| empty said ||| skipped\n" +
		"a ||| b ||| c\nd ||| e ||| f\ng ||| h ||| i\n"

	corrections := ParseCorrections(answer)
	if len(corrections) != 3 {
		t.Fatalf("got %d corrections, want 3 (max)", len(corrections))
	}
	if corrections[0].Better != "Die Lampe ist links vom Sofa" {
		t.Errorf("better = %q", corrections[0].Better)
	}
	numbered := ParseCorrections("3. Mengen ||| Amounts ||| English word needed\n- below the lam ||| below the lamp ||| typo")
	if len(numbered) != 2 || numbered[0].Said != "Mengen" || numbered[1].Said != "below the lam" {
		t.Errorf("list markers not removed: %+v", numbered)
	}
	if got := ParseCorrections("NONE"); len(got) != 0 {
		t.Errorf("NONE gave %d corrections", len(got))
	}
}

func TestReadChatStream(t *testing.T) {
	stream := strings.NewReader(
		"data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"}}]}\n\n" +
			"data: {\"choices\":[{\"delta\":{\"content\":\"lo\"}}]}\n\n" +
			"data: [DONE]\n\n")
	var text strings.Builder
	if err := readChatStream(stream, func(piece string) error { text.WriteString(piece); return nil }); err != nil {
		t.Fatal(err)
	}
	if text.String() != "Hello" {
		t.Errorf("text = %q", text.String())
	}

	cut := strings.NewReader("data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"}}]}\n")
	if err := readChatStream(cut, func(string) error { return nil }); err == nil {
		t.Error("a stream without [DONE] must be an error")
	}
}

func TestReviewLimiter(t *testing.T) {
	limiter := NewReviewLimiter()
	limiter.ReviewsPerHour = 2
	now := time.Now()
	limiter.now = func() time.Time { return now }

	if err := limiter.AllowReview("u1", "AAAA"); err != nil {
		t.Fatal(err)
	}
	if err := limiter.AllowReview("u1", "AAAA"); err != ErrAlreadyReviewed {
		t.Errorf("same round twice: %v", err)
	}
	if err := limiter.AllowReview("u1", "BBBB"); err != nil {
		t.Fatal(err)
	}
	if err := limiter.AllowReview("u1", "CCCC"); err != ErrTooManyReviews {
		t.Errorf("third review in an hour: %v", err)
	}

	now = now.Add(61 * time.Minute)
	if err := limiter.AllowReview("u1", "CCCC"); err != nil {
		t.Errorf("after an hour: %v", err)
	}
	if _, kept := limiter.reviewed["u1/AAAA"]; kept {
		t.Error("the review of an old round is never forgotten")
	}
}
