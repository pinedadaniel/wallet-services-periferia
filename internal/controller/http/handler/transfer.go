package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/pinedadaniel/wallet-service/internal/core/domain"
	"github.com/pinedadaniel/wallet-service/internal/core/usecase/transfer"
)

// TransferUseCase is the transfer behaviour the handler depends on.
type TransferUseCase interface {
	Execute(ctx context.Context, in transfer.Input) (domain.Transfer, error)
}

type createTransferRequest struct {
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	Amount        int64  `json:"amount"`
}

type transferResponse struct {
	ID            string    `json:"id"`
	FromAccountID string    `json:"from_account_id"`
	ToAccountID   string    `json:"to_account_id"`
	Amount        int64     `json:"amount"`
	CreatedAt     time.Time `json:"created_at"`
}

func newTransferResponse(t domain.Transfer) transferResponse {
	return transferResponse{
		ID:            t.ID,
		FromAccountID: t.FromAccountID,
		ToAccountID:   t.ToAccountID,
		Amount:        t.Amount,
		// The contract uses second precision in UTC (RFC 3339).
		CreatedAt: t.CreatedAt.UTC().Truncate(time.Second),
	}
}

// TransferHandler serves the transfer endpoints.
type TransferHandler struct {
	useCase TransferUseCase
}

// NewTransferHandler returns a TransferHandler.
func NewTransferHandler(useCase TransferUseCase) *TransferHandler {
	return &TransferHandler{useCase: useCase}
}

// Create handles POST /transfers.
func (h *TransferHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTransferRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeBadRequest(w, err)
		return
	}

	created, err := h.useCase.Execute(r.Context(), transfer.Input{
		FromAccountID: req.FromAccountID,
		ToAccountID:   req.ToAccountID,
		Amount:        req.Amount,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, newTransferResponse(created))
}
