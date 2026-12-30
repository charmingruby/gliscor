package endpoint

import (
	"net/http"

	"github.com/charmingruby/erebor/httpx"

	"github.com/charmingruby/gliscor/internal/shared/customerr"
)

func (e *Endpoint) GetTransactionV1(w http.ResponseWriter, r *http.Request) {
	transactionID, err := httpx.GetPathParam(r, "transaction_id")
	if err != nil {
		httpx.WriteBadRequest(w, r, err)
		return
	}

	output, err := e.uc.GetTransaction(r.Context(), r.Header.Get("X-Tenant-ID"), transactionID)
	if err != nil {
		customerr.HandleHTTPErr(w, r, err)
		return
	}

	httpx.WriteOKResponse(w, output)
}
