// Package account implements the account use cases.
package account

import (
	"context"

	"github.com/pinedadaniel/wallet-service/internal/core/domain"
)

// Repository is the storage the account use cases depend on.
type Repository interface {
	Save(ctx context.Context, account domain.Account) error
	FindByID(ctx context.Context, id string) (domain.Account, error)
}

// IDGenerator provides identifiers for new accounts.
type IDGenerator interface {
	NextID() string
}

// CreateInput holds the data needed to open an account.
type CreateInput struct {
	Owner          string
	InitialBalance int64
}

// UseCase creates and retrieves accounts.
type UseCase struct {
	repo Repository
	ids  IDGenerator
}

// New returns an account UseCase.
func New(repo Repository, ids IDGenerator) *UseCase {
	return &UseCase{repo: repo, ids: ids}
}

// Create opens a new account. Input is validated before an ID is reserved,
// so rejected requests do not leave gaps in the ID sequence.
func (uc *UseCase) Create(ctx context.Context, in CreateInput) (domain.Account, error) {
	if err := domain.ValidateAccount(in.Owner, in.InitialBalance); err != nil {
		return domain.Account{}, err
	}

	account, err := domain.NewAccount(uc.ids.NextID(), in.Owner, in.InitialBalance)
	if err != nil {
		return domain.Account{}, err
	}

	if err := uc.repo.Save(ctx, account); err != nil {
		return domain.Account{}, err
	}

	return account, nil
}

// Get returns the account with the given ID.
func (uc *UseCase) Get(ctx context.Context, id string) (domain.Account, error) {
	return uc.repo.FindByID(ctx, id)
}
