package handler

import (
	"context"
	"net/http"

	"github.com/pinedadaniel/wallet-services-periferia/internal/core/domain"
	"github.com/pinedadaniel/wallet-services-periferia/internal/core/usecase/account"
)

type AccountUseCase interface {
	Create(ctx context.Context, in account.CreateInput) (domain.Account, error)
	Get(ctx context.Context, id string) (domain.Account, error)
}

type createAccountRequest struct {
	Owner          string `json:"owner"`
	InitialBalance int64  `json:"initial_balance"`
}

type accountResponse struct {
	ID      string `json:"id"`
	Owner   string `json:"owner"`
	Balance int64  `json:"balance"`
}

func newAccountResponse(a domain.Account) accountResponse {
	return accountResponse{ID: a.ID, Owner: a.Owner, Balance: a.Balance}
}

type AccountHandler struct {
	useCase AccountUseCase
}

func NewAccountHandler(useCase AccountUseCase) *AccountHandler {
	return &AccountHandler{useCase: useCase}
}

func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createAccountRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeBadRequest(w, err)
		return
	}

	created, err := h.useCase.Create(r.Context(), account.CreateInput{
		Owner:          req.Owner,
		InitialBalance: req.InitialBalance,
	})
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, newAccountResponse(created))
}

func (h *AccountHandler) Get(w http.ResponseWriter, r *http.Request) {
	found, err := h.useCase.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newAccountResponse(found))
}
