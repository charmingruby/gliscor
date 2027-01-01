package usecase

import (
	"context"

	"github.com/charmingruby/gliscor/internal/query/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

type GetStatementOutput struct {
	Postings  []model.Posting
	UpperSeq  int64
	BeforeSeq int64
}

func (u *Usecase) GetStatement(ctx context.Context, filter model.StatementFilter) (GetStatementOutput, error) {
	limit := filter.Limit
	filter.Limit++

	postings, err := u.postingRepo.ListByAccount(ctx, filter)
	if err != nil {
		return GetStatementOutput{}, customerr.Internal("list projected postings", err)
	}

	output := GetStatementOutput{Postings: postings}
	if len(postings) > limit {
		output.Postings = postings[:limit]
		output.UpperSeq = filter.UpperSeq
		if output.UpperSeq == 0 {
			output.UpperSeq = postings[0].Sequence
		}

		output.BeforeSeq = postings[limit-1].Sequence
	}

	return output, nil
}
