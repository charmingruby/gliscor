package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/charmingruby/erebor/messaging/kafkax"
	"github.com/charmingruby/erebor/o11y/logging"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/sync/errgroup"

	"github.com/charmingruby/gliscor/config"
	"github.com/charmingruby/gliscor/internal/projector"
	cdc "github.com/charmingruby/gliscor/internal/projector/event/cdc_v1"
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

	runErr := consume(ctx, client, cfg)
	if errors.Is(runErr, context.Canceled) && ctx.Err() != nil {
		runErr = nil
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	return errors.Join(runErr, client.Disconnect(shutdownCtx))
}

func consume(ctx context.Context, client *mongo.Client, cfg *config.ProjectorConfig) error {
	events, err := projector.New(ctx, client.Database("query"))
	if err != nil {
		return err
	}

	brokers := strings.Split(cfg.KafkaBrokers, ",")
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		return listen(ctx, brokers, cfg.KafkaGroupID, cdc.Transactions, events.Transactions.Handle)
	})
	group.Go(func() error {
		return listen(ctx, brokers, cfg.KafkaGroupID, cdc.Postings, events.Postings.Handle)
	})

	return group.Wait()
}

func listen[T any](
	ctx context.Context,
	brokers []string,
	groupID, topic string,
	handle func(context.Context, T) error,
) error {
	broker := kafkax.NewListener(brokers, []string{topic}, groupID)
	logging.Log.Info("projector listening", "topic", topic, "group_id", groupID)

	err := broker.Listen(ctx, func(ctx context.Context, record kafkax.Record) error {
		var change cdc.Change[T]
		if err := json.Unmarshal(record.Value, &change); err != nil {
			return err
		}

		switch change.Operation {
		case "r", "c":
			return handle(ctx, change.After)
		default:
			return fmt.Errorf("unsupported CDC operation %q", change.Operation)
		}
	})

	return errors.Join(err, broker.Close())
}
