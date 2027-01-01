package usecase

import (
	"context"
	"encoding/base64"
	"encoding/json"

	"github.com/charmingruby/gliscor/internal/query/model"
	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

func (u *Usecase) GetStatement(ctx context.Context, filter model.StatementFilter) ([]model.Posting, string, error) {
	limit := filter.Limit
	filter.Limit++

	postings, err := u.postingRepo.ListByAccount(ctx, filter)
	if err != nil {
		return nil, "", customerr.Internal("list projected postings", err)
	}

	if len(postings) <= limit {
		return postings, "", nil
	}

	if filter.UpperSeq == 0 {
		filter.UpperSeq = postings[0].Sequence
	}
	filter.BeforeSeq = postings[limit-1].Sequence

	cursor, err := json.Marshal(filter)
	if err != nil {
		return nil, "", customerr.Internal("encode statement cursor", err)
	}

	return postings[:limit], base64.RawURLEncoding.EncodeToString(cursor), nil
}
