package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/charmingruby/erebor/o11y/logging"

	"github.com/charmingruby/gliscor/config"
	"github.com/charmingruby/gliscor/internal/projector"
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

	return projector.Run(ctx, cfg.MongoDBURI)
}
