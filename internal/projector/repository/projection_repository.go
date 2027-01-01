package repository

import (
	"context"
	"encoding/hex"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/charmingruby/gliscor/internal/projector/model"
)

const (
	Balances = "balances"
	Postings = "postings"
)

type ProjectionRepository struct {
	db       *mongo.Database
	balances *mongo.Collection
	postings *mongo.Collection
	pending  *mongo.Collection
}

func NewProjectionRepository(db *mongo.Database) *ProjectionRepository {
	return &ProjectionRepository{
		db: db, balances: db.Collection(Balances), postings: db.Collection(Postings),
		pending: db.Collection("pending_transactions"),
	}
}

func (r *ProjectionRepository) Prepare(ctx context.Context) error {
	if _, err := r.balances.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "tenant_id", Value: 1},
			{Key: "account_id", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return err
	}

	if _, err := r.postings.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tenant_id", Value: 1}, {Key: "account_id", Value: 1}, {Key: "account_seq", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		return err
	}

	_, err := r.pending.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "applied", Value: 1}, {Key: "first_seen_at", Value: 1}},
	})
	return err
}

func (r *ProjectionRepository) Transact(ctx context.Context, apply func(context.Context) error) error {
	session, err := r.db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(ctx context.Context) (any, error) {
		return nil, apply(ctx)
	})

	return err
}

func (r *ProjectionRepository) StageTransactionHeader(ctx context.Context, header model.Header, now time.Time) error {
	_, err := r.pending.UpdateByID(ctx, header.ID, bson.M{
		"$set":         bson.M{"header": header},
		"$setOnInsert": bson.M{"applied": false, "first_seen_at": now},
	}, options.UpdateOne().SetUpsert(true))
	return err
}

func (r *ProjectionRepository) StagePosting(ctx context.Context, posting model.Posting, now time.Time) error {
	key := "postings." + hex.EncodeToString([]byte(posting.ID))
	_, err := r.pending.UpdateByID(ctx, posting.TransactionID, bson.M{
		"$set":         bson.M{key: model.StagedPosting{Posting: posting}},
		"$setOnInsert": bson.M{"applied": false, "first_seen_at": now},
	}, options.UpdateOne().SetUpsert(true))
	if err != nil {
		return err
	}

	filter := bson.M{"tenant_id": posting.TenantID, "account_id": posting.AccountID}
	_, err = r.balances.UpdateOne(ctx, filter, bson.M{
		"$max":         bson.M{"observed_seq": posting.Sequence},
		"$setOnInsert": bson.M{"asset": posting.Asset},
	}, options.UpdateOne().SetUpsert(true))
	return err
}

func (r *ProjectionRepository) ListPendingTransactionIDs(ctx context.Context) ([]string, error) {
	cursor, err := r.pending.Find(ctx, bson.M{"applied": false, "header": bson.M{"$exists": true}},
		options.Find().SetProjection(bson.M{"_id": 1}).SetSort(bson.D{{Key: "first_seen_at", Value: 1}}))
	if err != nil {
		return nil, err
	}

	var rows []struct {
		ID string `bson:"_id"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	return ids, nil
}

func (r *ProjectionRepository) FindPendingTransaction(
	ctx context.Context,
	id string,
) (*model.PendingTransaction, error) {
	var pending model.PendingTransaction
	err := r.pending.FindOne(ctx, bson.M{"_id": id, "applied": false}).Decode(&pending)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}

	return &pending, err
}

func (r *ProjectionRepository) FindBalance(ctx context.Context, tenantID, accountID string) (*model.Balance, error) {
	filter := bson.M{"tenant_id": tenantID, "account_id": accountID}
	var balance model.Balance
	err := r.balances.FindOne(ctx, filter).Decode(&balance)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}

	return &balance, err
}

func (r *ProjectionRepository) SaveBalance(ctx context.Context, balance *model.Balance) error {
	filter := bson.M{"tenant_id": balance.TenantID, "account_id": balance.AccountID}
	_, err := r.balances.ReplaceOne(ctx, filter, balance)
	return err
}

func (r *ProjectionRepository) SaveAppliedTransaction(
	ctx context.Context,
	id string,
	postings []model.Posting,
	balances []*model.Balance,
) error {
	for _, balance := range balances {
		if err := r.SaveBalance(ctx, balance); err != nil {
			return err
		}
	}

	if _, err := r.postings.InsertMany(ctx, postings); err != nil {
		return err
	}

	_, err := r.pending.UpdateByID(ctx, id, bson.M{"$set": bson.M{"applied": true}})
	return err
}
