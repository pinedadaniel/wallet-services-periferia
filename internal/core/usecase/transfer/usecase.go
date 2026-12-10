// Package transfer implements the transfer use case.
package transfer

import (
	"context"
	"time"

	"github.com/pinedadaniel/wallet-service/internal/core/domain"
)

// Repository is the storage the transfer use case depends on.
type Repository interface {
	// UpdatePair applies update to both accounts atomically: either both
	// modified accounts are persisted or neither is.
	UpdatePair(ctx context.Context, fromID, toID string, update func(from, to *domain.Account) error) error
}

// IDGenerator provides identifiers for new transfers.
type IDGenerator interface {
	NextID() string
}

// Input holds the data needed to transfer funds.
type Input struct {
	FromAccountID string
	ToAccountID   string
	Amount        int64
}

// UseCase moves funds between accounts.
type UseCase struct {
	accounts Repository
	ids      IDGenerator
	now      func() time.Time
}

// New returns a transfer UseCase. now is injected so tests can control the
// transfer timestamp.
func New(accounts Repository, ids IDGenerator, now func() time.Time) *UseCase {
	return &UseCase{accounts: accounts, ids: ids, now: now}
}

// Execute transfers funds between two accounts.
//
// Validation runs in a fixed order that defines which error the caller
// sees: invalid input first, then missing accounts, then insufficient funds.
func (uc *UseCase) Execute(ctx context.Context, in Input) (domain.Transfer, error) {
	if err := domain.ValidateTransfer(in.FromAccountID, in.ToAccountID, in.Amount); err != nil {
		return domain.Transfer{}, err
	}

	err := uc.accounts.UpdatePair(ctx, in.FromAccountID, in.ToAccountID, func(from, to *domain.Account) error {
		return domain.MoveFunds(from, to, in.Amount)
	})
	if err != nil {
		return domain.Transfer{}, err
	}

	return domain.Transfer{
		ID:            uc.ids.NextID(),
		FromAccountID: in.FromAccountID,
		ToAccountID:   in.ToAccountID,
		Amount:        in.Amount,
		CreatedAt:     uc.now().UTC(),
	}, nil
}
