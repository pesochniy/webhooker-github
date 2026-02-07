package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"webhooker_github/internal/handler"
	"webhooker_github/internal/workers"
)

type Config struct {
	HTTPAddr string
}

func loadConfig() Config {
	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	return Config{
		HTTPAddr: httpAddr,
	}
}

func main() {
	cfg := loadConfig()

	pushQueue := make(chan handler.PushEvent, 100)
	h := &handler.WebhookHandler{
		PushQueue: pushQueue,
	}

	mux := http.NewServeMux()
	mux.Handle("/webhook", h)
	log.Println("server starting on", cfg.HTTPAddr)

	go workers.PushWorker(pushQueue)

	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: mux,
	}
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	close(pushQueue)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
