package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/charmingruby/erebor/httpx"
	"github.com/charmingruby/erebor/o11y/logging"
	"github.com/charmingruby/erebor/store/postgrex"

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

	db, err := postgrex.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logging.Log.Error("close database pool", "error", err)
		}
	}()

	db.SetMaxOpenConns(8)

	server, router := httpx.NewServer(cfg.Port)
	server.Addr = net.JoinHostPort(cfg.BindAddress, cfg.Port)
	if err := backoffice.New(router, db); err != nil {
		return fmt.Errorf("register backoffice: %w", err)
	}

	router.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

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
