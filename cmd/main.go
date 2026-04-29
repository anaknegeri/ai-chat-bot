package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/herupras/ai-chat-bot/backend/internal/di"
)

func main() {
	application, err := di.InitializeApp()
	if err != nil {
		log.Fatalf("failed to initialize application: %v", err)
	}

	listenAddr := application.ListenAddress()
	log.Printf("starting app: env=%s listen=%s", application.Config.App.Env, listenAddr)

	serverErr := make(chan error, 1)
	go func() {
		if err := application.HTTP.Listen(listenAddr); err != nil {
			serverErr <- err
		}
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case <-sigCtx.Done():
		log.Printf("shutdown signal received")
	case err := <-serverErr:
		if err != nil && !errors.Is(err, os.ErrClosed) {
			log.Fatalf("fiber server error: %v", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), application.Config.App.ShutdownTimeout)
	defer cancel()

	if err := application.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("failed graceful shutdown: %v", err)
	}

	log.Printf("application stopped gracefully")
}
