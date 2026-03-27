package main

import (
	"log"

	"github.com/Koval-Dmitrii/telegram_notes/internal/app"
	"github.com/Koval-Dmitrii/telegram_notes/internal/config"
)

func main() {
	cfg := config.New()
	if err := app.RunBot(cfg); err != nil {
		log.Fatal(err)
	}
}
