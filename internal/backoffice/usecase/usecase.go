package usecase

import (
	"context"

	"github.com/charmingruby/gliscor/internal/backoffice/model"
	"github.com/charmingruby/gliscor/internal/backoffice/repository"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type Usecase struct {
	replicas     *repository.ReplicaRepository
	accounts     *repository.AccountRepository
	transactions *repository.TransactionRepository
}

func New(
	replicas *repository.ReplicaRepository,
	accounts *repository.AccountRepository,
	transactions *repository.TransactionRepository,
) *Usecase {
	return &Usecase{replicas: replicas, accounts: accounts, transactions: transactions}
}

func (u *Usecase) CheckReplica(ctx context.Context) (*model.Replica, error) {
	replica, err := u.replicas.Fresh(ctx)
	if err != nil || replica == nil {
		return nil, replicaNotReady(err)
	}

	return replica, nil
}

func replicaNotReady(err error) error {
	return customerr.New(customerr.TypeUnavailable, "replica not ready", err).WithCode("replica_not_ready")
}
