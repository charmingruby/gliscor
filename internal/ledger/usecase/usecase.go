package usecase

import "github.com/charmingruby/gliscor/internal/ledger/repository"

type Usecase struct {
	txManager *repository.TransactionManager
}

func New(txManager *repository.TransactionManager) *Usecase {
	return &Usecase{txManager: txManager}
}
