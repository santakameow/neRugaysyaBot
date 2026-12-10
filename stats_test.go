package main

import (
	"context"
	"path/filepath"
	"testing"
)

func TestIncrementSwearCountAtMilestone(t *testing.T) {
	ctx := context.Background()
	db, err := InitDB(filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	const userID int64 = 42
	const swearMilestone = 1000
	if count, err := incrementSwearCount(ctx, db, userID, swearMilestone-1); err != nil || count != swearMilestone-1 {
		t.Fatalf("initial count=%d err=%v", count, err)
	}

	// Repeated profane words count separately; clean words don't count.
	hits := FindProfanity("привет сука бля сука")
	if len(hits) != 3 {
		t.Fatalf("expected 3 hits, got %v", hits)
	}

	counts := make(chan int, 2)
	for range 2 {
		go func() {
			count, err := incrementSwearCount(ctx, db, userID, len(hits))
			if err != nil {
				t.Errorf("increment: %v", err)
			}
			counts <- count
		}()
	}
	first, second := <-counts, <-counts
	if first > second {
		first, second = second, first
	}
	if first != swearMilestone+2 || second != swearMilestone+5 {
		t.Fatalf("got counts %d and %d, want %d and %d", first, second, swearMilestone+2, swearMilestone+5)
	}
	if achievementReply("Саша", first-len(hits), first) == "" || achievementReply("Саша", second-len(hits), second) != "" {
		t.Fatal("expected only the first increment to unlock the achievement")
	}
}
