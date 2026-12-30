package endpoint

import (
	"net/http"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

func (e *Endpoint) GetAccountV1(w http.ResponseWriter, r *http.Request) {
	accountID, err := httpx.GetPathParam(r, "account_id")
	if err != nil {
		httpx.WriteBadRequest(w, r, err)
		return
	}

	output, err := e.uc.GetAccount(r.Context(), r.Header.Get("X-Tenant-ID"), accountID)
	if err != nil {
		customerr.HandleHTTPErr(w, r, err)
		return
	}

	httpx.WriteOKResponse(w, output)
}
