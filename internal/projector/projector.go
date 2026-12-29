package projector

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/charmingruby/erebor/o11y/logging"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func Run(ctx context.Context, mongoDBURI string) error {
	client, err := mongo.Connect(options.Client().ApplyURI(mongoDBURI))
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
