package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/charmingruby/gliscor/internal/query/model"
)

type PostingRepository struct {
	postings *mongo.Collection
}

func NewPostingRepository(db *mongo.Database) *PostingRepository {
	return &PostingRepository{postings: db.Collection("postings")}
}

func (r *PostingRepository) ListByAccount(ctx context.Context, input model.StatementFilter) ([]model.Posting, error) {
	filter := bson.M{"tenant_id": input.TenantID, "account_id": input.AccountID}
	if input.BeforeSeq > 0 {
		filter["account_seq"] = bson.M{"$lt": input.BeforeSeq}
	}

	dates := bson.M{}
	if input.From != nil {
		dates["$gte"] = mongoDateBoundary(*input.From)
	}
	if input.To != nil {
		dates["$lt"] = mongoDateBoundary(*input.To)
	}
	if len(dates) > 0 {
		filter["committed_at"] = dates
	}

	page := options.Find().SetSort(bson.D{{Key: "account_seq", Value: -1}}).SetLimit(int64(input.Limit))
	cursor, err := r.postings.Find(ctx, filter, page)
	if err != nil {
		return nil, err
	}

	postings := make([]model.Posting, 0, input.Limit)
	if err := cursor.All(ctx, &postings); err != nil {
		return nil, err
	}

	return postings, nil
}

func mongoDateBoundary(date time.Time) time.Time {
	millisecond := date.Truncate(time.Millisecond)
	if date.After(millisecond) {
		return millisecond.Add(time.Millisecond)
	}

	return millisecond
}
