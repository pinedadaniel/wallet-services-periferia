package transfer

import (
	"context"
	"time"

	"github.com/pinedadaniel/wallet-services-periferia/internal/core/domain"
)

type Repository interface {
	// UpdatePair must persist both modified accounts or neither.
	UpdatePair(ctx context.Context, fromID, toID string, update func(from, to *domain.Account) error) error
}

type IDGenerator interface {
	NextID() string
}

type Input struct {
	FromAccountID string
	ToAccountID   string
	Amount        int64
}

type UseCase struct {
	accounts Repository
	ids      IDGenerator
	now      func() time.Time // injected to make timestamps testable
}

func New(accounts Repository, ids IDGenerator, now func() time.Time) *UseCase {
	return &UseCase{accounts: accounts, ids: ids, now: now}
}

// Execute checks in a fixed order that defines which error the caller sees:
// invalid input, then missing accounts, then insufficient funds.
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
