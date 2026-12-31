package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	server := &http.Server{
		Addr:    "127.0.0.1:7878",
		Handler: mux,
	}

	slog.Info("Listening on address ", "address", server.Addr)
	go func() {
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("Server starting failed", "error", err)
		}
	}()

	deployer, err := NewDockerDeployer()
	if err != nil {
		slog.Error("Failed starting deployer", "error", err)
		os.Exit(1)
	}

	_, se := deployer.Start(ctx, Container{
		Name:  "whoami",
		Image: "traefik/whoami",
	})

	if se != nil {
		slog.Error("Failed starting whoami", "error", se)
	}

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Error shutting down server: %v", err)
	}
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]string{"status": "healthy"}); err != nil {
		log.Printf("Unhealthy: %v", err)
	}
}
