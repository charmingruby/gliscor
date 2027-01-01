package usecase

import "github.com/charmingruby/gliscor/internal/query/repository"

type Usecase struct {
	balanceRepo *repository.BalanceRepository
	postingRepo *repository.PostingRepository
}

func New(balanceRepo *repository.BalanceRepository, postingRepo *repository.PostingRepository) *Usecase {
	return &Usecase{balanceRepo: balanceRepo, postingRepo: postingRepo}
}
