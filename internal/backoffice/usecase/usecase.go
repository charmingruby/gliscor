package usecase

import "github.com/charmingruby/gliscor/internal/backoffice/repository"

type Usecase struct {
	accounts     *repository.AccountRepository
	transactions *repository.TransactionRepository
}

func New(
	accounts *repository.AccountRepository,
	transactions *repository.TransactionRepository,
) *Usecase {
	return &Usecase{accounts: accounts, transactions: transactions}
}
