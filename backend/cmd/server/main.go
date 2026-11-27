package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"infrastructure-learning/backend/internal/config"
	"infrastructure-learning/backend/internal/httpapi"
)

func main() {
	cfg, err := config.Load()
	if err != nil { slog.Error("configuration invalid", "error", err); os.Exit(2) }
	root := cfg.CurriculumPath
	if !filepath.IsAbs(root) { root = filepath.Clean(root) }
	_, curriculumErr := os.Stat(root)
	readiness := httpapi.Readiness{SupabaseConfigured: cfg.SupabaseURL != "" && cfg.SupabaseSecret != "", CurriculumValid: curriculumErr == nil, AIStatus: "disabled"}
	if cfg.AIEnabled { readiness.AIStatus = "configured" }
	if curriculumErr != nil { slog.Warn("curriculum is not available", "status", "not_ready") }
	if !readiness.SupabaseConfigured { slog.Warn("hosted Supabase is not configured", "status", "not_ready") }
	if readiness.SupabaseConfigured { slog.Warn("hosted schema validation is pending implementation", "status", "not_ready") }
	mux := http.NewServeMux()
	mux.HandleFunc("/health", httpapi.HealthHandler(func() httpapi.Readiness { return readiness }))
	server := &http.Server{Addr: cfg.Address(), Handler: httpapi.LocalAccess(mux, cfg.Address(), cfg.WebOrigin), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	slog.Info("backend listening", "address", cfg.Address(), "readiness", readiness.Ready())
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed { slog.Error("server stopped", "error", err); os.Exit(1) }
}
