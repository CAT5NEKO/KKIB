package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	cryptoadapter "kkib/backend/internal/adapter/crypto"
	httpadapter "kkib/backend/internal/adapter/http"
	mailadapter "kkib/backend/internal/adapter/mail"
	postgresadapter "kkib/backend/internal/adapter/postgres"
	adminapp "kkib/backend/internal/application/admin"
	authapp "kkib/backend/internal/application/auth"
	ledgerapp "kkib/backend/internal/application/ledger"
	"kkib/backend/internal/config"
	"kkib/backend/internal/platform/clock"
	"kkib/backend/internal/platform/codes"
	"kkib/backend/internal/platform/password"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	store, err := postgresadapter.NewStore(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect database", "error", err)
		os.Exit(1)
	}
	defer store.Close()
	mailer := mailadapter.SMTPMailer{
		Addr:     cfg.SMTPAddr,
		From:     cfg.SMTPFrom,
		Username: cfg.SMTPUsername,
		Password: cfg.SMTPPassword,
		Timeout:  cfg.SMTPTimeout,
	}
	authService := authapp.NewService(
		store,
		password.New(),
		codes.NewHasher([]byte(cfg.AuthPepper)),
		mailer,
		clock.System{},
		codes.Generator{},
		cryptoadapter.ProofVerifier{},
		cfg.PublicOrigin,
	)
	ledgerService := ledgerapp.NewService(store, clock.System{})
	adminService := adminapp.NewService(store, clock.System{})
	handler := httpadapter.New(cfg, logger, authService, ledgerService, adminService).Handler()
	server := httpadapter.NewHTTPServer(cfg, handler)
	startCleanup(ctx, store, logger)
	go func() {
		logger.Info("api server started", "addr", cfg.Addr, "env", cfg.AppEnv)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("api server failed", "error", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("api server shutdown failed", "error", err)
	}
}

const cleanupInterval = time.Hour

func startCleanup(ctx context.Context, store *postgresadapter.Store, logger *slog.Logger) {
	run := func() {
		started := time.Now()
		if err := store.CleanupExpired(ctx, started); err != nil && ctx.Err() == nil {
			logger.Error("cleanup failed", "error", err)
		}
	}
	run()
	go func() {
		ticker := time.NewTicker(cleanupInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				run()
			}
		}
	}()
}
