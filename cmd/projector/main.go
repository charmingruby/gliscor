package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/charmingruby/erebor/o11y/logging"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/charmingruby/gliscor/config"
)

func main() {
	log := logging.InitLogger()
	if err := run(); err != nil {
		log.Error("projector stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	defer stop()

	cfg, err := config.LoadProjector()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	client, err := mongo.Connect(options.Client().ApplyURI(cfg.MongoDBURI))
	if err != nil {
		return fmt.Errorf("open MongoDB client: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	pingErr := client.Ping(pingCtx, nil)
	cancel()

	if pingErr == nil {
		logging.Log.Info("projector worker ready")
		<-ctx.Done()
	} else {
		pingErr = fmt.Errorf("ping MongoDB: %w", pingErr)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return errors.Join(pingErr, client.Disconnect(shutdownCtx))
}
