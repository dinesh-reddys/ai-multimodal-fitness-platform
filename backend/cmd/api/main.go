package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/analysis"
	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/cache"
	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/config"
	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/httpapi"
	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/llm"
	"github.com/dinesh-reddys/ai-multimodal-fitness-platform/backend/internal/payments"
)

func main() {
	cfg := config.Load()
	store := cache.NewStore(cfg)
	llmClient := llm.NewClient(cfg)
	analyzer := analysis.NewService(analysis.Options{
		Cache:         store,
		LLM:           llmClient,
		MaxImageBytes: cfg.MaxImageBytes,
	})

	router := httpapi.NewRouter(cfg, analyzer, payments.NewStripeWebhookHandler(cfg))
	server := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      45 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	go func() {
		log.Printf("fitai-api listening on %s", cfg.Addr())
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
