package main

import (
	"strings"
	"testing"
)

func TestAchievementReply(t *testing.T) {
	for _, a := range achievements {
		reply := achievementReply("Саша", a.count-1, a.count)
		if !strings.Contains(reply, "Саша") || !strings.Contains(reply, "«"+a.title+"»") {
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
	if !strings.Contains(reply, "«Первый мат»") || !strings.Contains(reply, "«67»") {
		t.Fatalf("expected both achievements, got %q", reply)
	}
}

func TestAchievementProgress(t *testing.T) {
	for _, a := range achievements {
		title := "«" + a.title + "»"
		before := achievementProgress(a.count - 1)
		if strings.Contains(before, title) == a.secret {
			t.Errorf("unexpected visibility before unlocking %s", title)
		}
		if after := achievementProgress(a.count); !strings.Contains(after, "✅ "+title) {
			t.Errorf("missing unlocked %s", title)
		}
	}
}
