package usecase

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/charmingruby/gliscor/internal/projector/model"
)

func (u *Usecase) ProcessPendingTransactions(ctx context.Context) error {
	for {
		ids, err := u.projectionRepo.ListPendingTransactionIDs(ctx)
		if err != nil {
			return err
		}

		progress := false
		for _, id := range ids {
			applied := false
			err := u.projectionRepo.Transact(ctx, func(ctx context.Context) error {
				var applyErr error
				applied, applyErr = u.applyPendingTransaction(ctx, id)
				return applyErr
			})
			if err != nil {
				return fmt.Errorf("apply transaction %s: %w", id, err)
			}

			progress = progress || applied
		}
		if !progress {
			return nil
		}
	}
}

func (u *Usecase) applyPendingTransaction(ctx context.Context, id string) (bool, error) {
	pending, err := u.projectionRepo.FindPendingTransaction(ctx, id)
	if err != nil || pending == nil {
		return false, err
	}

	postings, err := u.transactionPostings(pending)
	if err != nil || len(postings) == 0 {
		return false, err
	}

	balances, err := u.readyBalances(ctx, postings)
	if err != nil || len(balances) == 0 {
		return false, err
	}

	for index, posting := range postings {
		if err := applyPosting(balances[index], posting); err != nil {
			return false, err
		}
	}

	if err := u.projectionRepo.SaveAppliedTransaction(ctx, id, postings, balances); err != nil {
		return false, err
	}

	return true, nil
}

func (u *Usecase) transactionPostings(pending *model.PendingTransaction) ([]model.Posting, error) {
	header := pending.Header
	if header == nil || len(pending.Postings) < 2 {
		return nil, nil
	}
	if len(pending.Postings) != 2 {
		return nil, fmt.Errorf("expected two postings for transaction %s", header.ID)
	}

	postings := make([]model.Posting, 0, 2)
	for _, entry := range pending.Postings {
		if entry.Posting.TenantID != header.TenantID || entry.Posting.TransactionID != header.ID {
			return nil, fmt.Errorf("posting %s does not match its transaction", entry.Posting.ID)
		}

		posting := entry.Posting
		posting.CommittedAt = header.CommittedAt
		postings = append(postings, posting)
	}

	first, second := postings[0], postings[1]
	if first.AccountID == second.AccountID || first.Asset != second.Asset ||
		first.AmountMinor == math.MinInt64 || first.AmountMinor != -second.AmountMinor {
		return nil, fmt.Errorf("transaction %s is not balanced", header.ID)
	}

	return postings, nil
}

func (u *Usecase) readyBalances(ctx context.Context, postings []model.Posting) ([]*model.Balance, error) {
	balances := make([]*model.Balance, 0, len(postings))
	for _, posting := range postings {
		balance, err := u.projectionRepo.FindBalance(ctx, posting.TenantID, posting.AccountID)
		if err != nil {
			return nil, err
		}
		if balance == nil {
			continue
		}
		if posting.Sequence <= balance.AppliedSeq {
			return nil, fmt.Errorf("posting %s conflicts with applied sequence %d", posting.ID, balance.AppliedSeq)
		}
		if posting.Sequence > balance.AppliedSeq+1 {
			if balance.GapSince == nil {
				now := time.Now().UTC()
				balance.GapSince = &now
				if err := u.projectionRepo.SaveBalance(ctx, balance); err != nil {
					return nil, err
				}
			}
			continue
		}

		balances = append(balances, balance)
	}
	if len(balances) < len(postings) {
		return nil, nil
	}

	return balances, nil
}

func applyPosting(balance *model.Balance, posting model.Posting) error {
	amount := posting.AmountMinor
	switch {
	case balance.Asset != posting.Asset:
		return fmt.Errorf("asset mismatch for account %s", balance.AccountID)
	case amount > 0 && balance.PostedBalanceMinor > math.MaxInt64-amount,
		amount < 0 && balance.PostedBalanceMinor < math.MinInt64-amount:
		return fmt.Errorf("balance overflow for account %s", balance.AccountID)
	}

	balance.PostedBalanceMinor += amount
	balance.AvailableBalanceMinor += amount
	balance.AppliedSeq = posting.Sequence
	balance.AsOf = posting.CommittedAt
	if balance.AppliedSeq >= balance.ObservedSeq {
		balance.GapSince = nil
	}

	return nil
}
