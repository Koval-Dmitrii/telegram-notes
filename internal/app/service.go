package app

import (
	"context"
	"database/sql"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Koval-Dmitrii/telegram_notes/internal/config"
	noteapi "github.com/Koval-Dmitrii/telegram_notes/internal/controller/note"
	noterepo "github.com/Koval-Dmitrii/telegram_notes/internal/repository/note"
	noteuc "github.com/Koval-Dmitrii/telegram_notes/internal/usecase/note"
	desc "github.com/Koval-Dmitrii/telegram_notes/pkg/api/note/v1"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	_ "modernc.org/sqlite"
)

func RunService(cfg *config.Config) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	db, err := sql.Open("sqlite", cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}

	// Apply migrations
	migration, err := os.ReadFile("migrations/001_init.sql")
	if err != nil {
		log.Printf("failed to read migration file: %v", err)
	} else {
		if _, err := db.Exec(string(migration)); err != nil {
			log.Fatalf("failed to apply migration: %v", err)
		}
		log.Println("migrations applied")
	}

	repo := noterepo.New(db)
	usecase := noteuc.NewNoteService(repo)
	controller := noteapi.NewNoteServer(usecase)

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	desc.RegisterNoteServiceServer(s, controller)

	go func() {
		log.Printf("gRPC server listening at %v", lis.Addr())
		if err := s.Serve(lis); err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	go func() {
		mux := runtime.NewServeMux()
		opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
		err := desc.RegisterNoteServiceHandlerFromEndpoint(ctx, mux, cfg.GRPCAddr, opts)
		if err != nil {
			log.Fatalf("failed to register gateway: %v", err)
		}

		log.Printf("HTTP gateway listening at %v", cfg.HTTPAddr)
		if err := http.ListenAndServe(cfg.HTTPAddr, mux); err != nil {
			log.Fatalf("failed to serve http: %v", err)
		}
	}()

	<-ctx.Done()
	s.GracefulStop()
}
