package usecase

import "github.com/charmingruby/gliscor/internal/backoffice/repository"

type Usecase struct {
	accountRepo     *repository.AccountRepository
	transactionRepo *repository.TransactionRepository
}

func New(
	accountRepo *repository.AccountRepository,
	transactionRepo *repository.TransactionRepository,
) *Usecase {
	return &Usecase{accountRepo: accountRepo, transactionRepo: transactionRepo}
}
