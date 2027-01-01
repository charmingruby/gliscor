package endpoint

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

func (e *Endpoint) GetBalanceV1(w http.ResponseWriter, r *http.Request) {
	accountID, err := httpx.GetPathParam(r, "account_id")
	if err != nil {
		httpx.WriteBadRequest(w, r, err)
		return
	}

	var minSeq int64
	query := r.URL.Query()
	if query.Has("min_seq") {
		minSeq, err = strconv.ParseInt(query.Get("min_seq"), 10, 64)
		if err != nil || minSeq < 0 {
			httpx.WriteBadRequest(w, r, errors.New("min_seq must be a non-negative integer"))
			return
		}
	}

	balance, err := e.uc.GetBalance(r.Context(), r.Header.Get("X-Tenant-ID"), accountID, minSeq)
	if err != nil {
		customerr.HandleHTTPErr(w, r, err)
		return
	}

	httpx.WriteOKResponse(w, balance)
}
