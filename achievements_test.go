package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mymmrac/telego"
)

func TestHandleAchievements(t *testing.T) {
	ctx := context.Background()
	db, err := InitDB(filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	msg := &telego.Message{From: &telego.User{ID: 42}}
	reply, err := handleAchievements(ctx, db, msg)
	if err != nil || !strings.Contains(reply, "Первый мат - 0/1") {
		t.Fatalf("new user: reply=%q err=%v", reply, err)
	}
	if _, err := incrementSwearCount(ctx, db, 42, 1); err != nil {
		t.Fatal(err)
	}
	reply, err = handleAchievements(ctx, db, msg)
	if err != nil || !strings.Contains(reply, "Первый мат - открыто") {
		t.Fatalf("known user: reply=%q err=%v", reply, err)
	}
	msg.SenderChat = &telego.Chat{ID: -123}
	reply, err = handleAchievements(ctx, db, msg)
	if err != nil || !strings.Contains(reply, "от своего имени") {
		t.Fatalf("anonymous sender: reply=%q err=%v", reply, err)
	}
}

func TestAchievementReply(t *testing.T) {
	for _, a := range achievements {
		reply := achievementReply("Саша", a.count-1, a.count)
		if !strings.HasPrefix(reply, "Саша, открыта ") || !strings.HasSuffix(reply, ": "+a.title) {
			t.Errorf("unexpected reply for %d: %q", a.count, reply)
		}
	}
	for _, count := range []int{2, 66, 68, 999, 1001, 1487, 1489} {
		if reply := achievementReply("Саша", count-1, count); reply != "" {
			t.Errorf("unexpected reply for %d: %q", count, reply)
		}
	}
}

func TestAchievementReplyIncludesMultipleUnlocks(t *testing.T) {
	reply := achievementReply("Саша", 0, 68)
	if reply != "Саша, открыта ачивка: Первый мат\nСаша, открыта секретная ачивка: 67" {
		t.Fatalf("expected both achievements, got %q", reply)
	}
}

func TestAchievementProgress(t *testing.T) {
	for _, a := range achievements {
		prefix := "\n" + a.title + " - "
		before := achievementProgress(a.count - 1)
		if strings.Contains(before, prefix) == a.secret {
			t.Errorf("unexpected visibility before unlocking %s", a.title)
		}
		if after := achievementProgress(a.count); !strings.Contains(after, prefix+"открыто") {
			t.Errorf("missing unlocked %s", a.title)
		}
	}
}
