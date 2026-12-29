package usecase

import "github.com/charmingruby/gliscor/internal/ledger/repository"

type Usecase struct {
	tx *repository.TransactionManager
}

func New(tx *repository.TransactionManager) *Usecase {
	return &Usecase{tx: tx}
}
