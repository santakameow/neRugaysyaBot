package main

import (
	"fmt"
	"strings"
)

type achievement struct {
	count  int
	title  string
	secret bool
}

// Keep achievements in ascending order for the progress list.
var achievements = []achievement{
	{count: 1, title: "Первый мат"},
	{count: 67, title: "67", secret: true},
	{count: 1000, title: "Просто афигевший"},
	{count: 1488, title: "Гитлерёнок", secret: true},
}

func achievementReply(name string, before, count int) string {
	var unlocked []string
	for _, a := range achievements {
		if before < a.count && a.count <= count {
			kind := "Достижение"
			if a.secret {
				kind = "Секретное достижение"
			}
			unlocked = append(unlocked, fmt.Sprintf("🏆 %s, открыто: «%s»!\n%s · Счётчик: %d", name, a.title, kind, count))
		}
	}
	return strings.Join(unlocked, "\n\n")
}

func achievementProgress(count int) string {
	var out strings.Builder
	fmt.Fprintf(&out, "🏆 Твои достижения · Счётчик: %d", count)
	for _, a := range achievements {
		switch {
		case count >= a.count:
			fmt.Fprintf(&out, "\n✅ «%s» · %d", a.title, a.count)
		case !a.secret:
			fmt.Fprintf(&out, "\n🔒 «%s» · %d/%d", a.title, count, a.count)
		}
	}
	return out.String()
}
