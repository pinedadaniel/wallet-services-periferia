package account

import (
	"context"

	"github.com/pinedadaniel/wallet-services-periferia/internal/core/domain"
)

type Repository interface {
	Save(ctx context.Context, account domain.Account) error
	FindByID(ctx context.Context, id string) (domain.Account, error)
}

type IDGenerator interface {
	NextID() string
}

type CreateInput struct {
	Owner          string
	InitialBalance int64
}

type UseCase struct {
	repo Repository
	ids  IDGenerator
}

func New(repo Repository, ids IDGenerator) *UseCase {
	return &UseCase{repo: repo, ids: ids}
}

// Create validates input before reserving an ID, so rejected requests do
// not leave gaps in the ID sequence.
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

func (uc *UseCase) Get(ctx context.Context, id string) (domain.Account, error) {
	return uc.repo.FindByID(ctx, id)
}
