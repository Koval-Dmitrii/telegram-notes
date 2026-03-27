package app

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/Koval-Dmitrii/telegram_notes/internal/bot"
	"github.com/Koval-Dmitrii/telegram_notes/internal/config"
	desc "github.com/Koval-Dmitrii/telegram_notes/pkg/api/note/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	tele "gopkg.in/telebot.v3"
)

func RunBot(cfg *config.Config) error {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	conn, err := grpc.DialContext(ctx, cfg.GRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return err
	}
	defer conn.Close()

	client := desc.NewNoteServiceClient(conn)

	pref := tele.Settings{
		Token:  cfg.TelegramToken,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	b, err := tele.NewBot(pref)
	if err != nil {
		return err
	}

	botHandler := bot.New(client)
	botHandler.Register(b)

	log.Println("Bot started")
	go b.Start()

	<-ctx.Done()
	b.Stop()
	return nil
}
