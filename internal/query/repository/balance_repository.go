package repository

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/charmingruby/gliscor/internal/query/model"
)

type BalanceRepository struct {
	balances *mongo.Collection
}

func NewBalanceRepository(db *mongo.Database) *BalanceRepository {
	return &BalanceRepository{balances: db.Collection("balances")}
}

func (r *BalanceRepository) FindByAccount(ctx context.Context, tenantID, accountID string) (*model.Balance, error) {
	filter := bson.M{"tenant_id": tenantID, "account_id": accountID, "applied_seq": bson.M{"$gt": 0}}

	var balance model.Balance
	err := r.balances.FindOne(ctx, filter).Decode(&balance)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &balance, nil
}
