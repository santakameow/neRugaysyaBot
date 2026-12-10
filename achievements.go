package main

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/mymmrac/telego"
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
			kind := "открыта ачивка"
			if a.secret {
				kind = "открыта секретная ачивка"
			}
			unlocked = append(unlocked, fmt.Sprintf("%s, %s: %s", name, kind, a.title))
		}
	}
	return strings.Join(unlocked, "\n")
}

func handleAchievements(ctx context.Context, db *sql.DB, msg *telego.Message) (string, error) {
	if msg == nil {
		return "", nil
	}
	if msg.From == nil || msg.SenderChat != nil {
		return "Не вижу, кто отправил команду. Напиши /achievements от своего имени или в личке с ботом.", nil
	}
	count, err := getSwearCount(ctx, db, msg.From.ID)
	if err != nil {
		return "", err
	}
	return achievementProgress(count), nil
}

func achievementProgress(count int) string {
	var out strings.Builder
	fmt.Fprintf(&out, "Ачивки - счётчик: %d", count)
	for _, a := range achievements {
		switch {
		case count >= a.count:
			fmt.Fprintf(&out, "\n%s - открыто", a.title)
		case !a.secret:
			fmt.Fprintf(&out, "\n%s - %d/%d", a.title, count, a.count)
		}
	}
	return out.String()
}
