package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/charmingruby/erebor/httpx"
	"github.com/charmingruby/erebor/o11y/logging"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/charmingruby/gliscor/config"
	"github.com/charmingruby/gliscor/internal/query"
)

const shutdownTimeout = 30 * time.Second

func main() {
	if err := run(); err != nil {
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
	)
	defer stop()

	log := logging.InitLogger()

	cfg, err := config.LoadQuery()
	if err != nil {
		log.Error("config: error loading config", "error", err)
		return err
	}

	client, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoDBURI).SetTimeout(2 * time.Second))
	if err != nil {
		log.Error("mongodb: client error", "error", err)
		return err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = client.Ping(pingCtx, nil)
	cancel()
	if err != nil {
		log.Error("mongodb: connection error", "error", err)
		return errors.Join(err, client.Disconnect(ctx))
	}
	log.Info("mongodb: connected")

	srv, router := httpx.NewServer(cfg.Port)
	query.New(router, client.Database("query"))

	shutdownErrCh := make(chan error, 1)
	go shutdown(ctx, log, shutdownErrCh, srv, client)

	log.Info("server: running...", "port", cfg.Port)
	if err := srv.Start(); err != nil {
		log.Error("server: start error", "error", err)

		stop()
		<-shutdownErrCh
		return err
	}

	if err := <-shutdownErrCh; err != nil {
		log.Error("shutdown: shutdown error", "error", err)
		return err
	}

	log.Info("shutdown: gracefully shutdown")
	return nil
}

func shutdown(
	ctx context.Context,
	log *slog.Logger,
	errCh chan error,
	srv *httpx.Server,
	client *mongo.Client,
) {
	<-ctx.Done()
	log.Info("shutdown: signal received, starting graceful shutdown...")

	ctxTimeout, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	var err error

	if closeErr := srv.Close(ctxTimeout); closeErr != nil {
		if errors.Is(closeErr, context.DeadlineExceeded) {
			closeErr = errors.New("http server: deadline exceeded, forcing shutdown")
		}

		err = errors.Join(err, closeErr)
	}

	if closeErr := client.Disconnect(ctxTimeout); closeErr != nil {
		err = errors.Join(err, closeErr)
	}

	errCh <- err
}
