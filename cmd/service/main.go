package main

import (
	"github.com/Koval-Dmitrii/telegram_notes/internal/app"
	"github.com/Koval-Dmitrii/telegram_notes/internal/config"
)

func main() {
	cfg := config.New()
	app.RunService(cfg)
}
