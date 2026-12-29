package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/charmingruby/erebor/httpx"
	"github.com/charmingruby/erebor/o11y/logging"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/charmingruby/gliscor/config"
	"github.com/charmingruby/gliscor/internal/backoffice"
)

func main() {
	log := logging.InitLogger()
	if err := run(); err != nil {
		log.Error("backoffice stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stopSignal := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer stopSignal()

	cfg, err := config.LoadBackoffice()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, err := sqlx.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open replica pool: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logging.Log.Error("close replica pool", "error", err)
		}
	}()
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)

	server, router := httpx.NewServer(cfg.Port)
	backoffice.RegisterReadiness(router, db)

	ctx, stop := context.WithCancel(ctx)
	defer stop()

	shutdown := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		shutdown <- server.Close(shutdownCtx)
	}()

	logging.Log.Info("backoffice listening", "port", cfg.Port)
	startErr := server.Start()
	stop()

	return errors.Join(startErr, <-shutdown)
}
