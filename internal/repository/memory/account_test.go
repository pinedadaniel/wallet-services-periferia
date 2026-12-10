package memory

import (
	"context"
	"errors"
	"testing"

	"github.com/pinedadaniel/wallet-services-periferia/internal/core/domain"
)

func newRepositoryWith(t *testing.T, accounts ...domain.Account) *AccountRepository {
	t.Helper()

	repo := NewAccountRepository()
	for _, account := range accounts {
		if err := repo.Save(context.Background(), account); err != nil {
			t.Fatalf("save %s: %v", account.ID, err)
		}
	}

	return repo
}

func TestFindByID(t *testing.T) {
	ctx := context.Background()
	want := domain.Account{ID: "acc_1", Owner: "Ana", Balance: 100}
	repo := newRepositoryWith(t, want)

	got, err := repo.FindByID(ctx, "acc_1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Errorf("account = %+v, want %+v", got, want)
	}

	if _, err := repo.FindByID(ctx, "acc_404"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("error = %v, want %v", err, domain.ErrAccountNotFound)
	}
}

func TestUpdatePairPersistsChangesOnSuccess(t *testing.T) {
	ctx := context.Background()
	repo := newRepositoryWith(t,
		domain.Account{ID: "acc_1", Balance: 100},
		domain.Account{ID: "acc_2", Balance: 0},
	)

	err := repo.UpdatePair(ctx, "acc_1", "acc_2", func(from, to *domain.Account) error {
		return domain.MoveFunds(from, to, 40)
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertBalance(t, repo, "acc_1", 60)
	assertBalance(t, repo, "acc_2", 40)
}

func TestUpdatePairDiscardsChangesOnError(t *testing.T) {
	ctx := context.Background()
	repo := newRepositoryWith(t,
		domain.Account{ID: "acc_1", Balance: 100},
		domain.Account{ID: "acc_2", Balance: 0},
	)
	errUpdate := errors.New("update failed")

	err := repo.UpdatePair(ctx, "acc_1", "acc_2", func(from, to *domain.Account) error {
		from.Balance -= 40 // partial change that must not be persisted
		return errUpdate
	})

	if !errors.Is(err, errUpdate) {
		t.Fatalf("error = %v, want %v", err, errUpdate)
	}
	assertBalance(t, repo, "acc_1", 100)
	assertBalance(t, repo, "acc_2", 0)
}

func TestUpdatePairRejectsInvalidPairs(t *testing.T) {
	repo := newRepositoryWith(t, domain.Account{ID: "acc_1", Balance: 100})

	tests := []struct {
		name    string
		fromID  string
		toID    string
		wantErr error
	}{
		{name: "same account", fromID: "acc_1", toID: "acc_1", wantErr: domain.ErrSameAccount},
		{name: "unknown source", fromID: "acc_404", toID: "acc_1", wantErr: domain.ErrAccountNotFound},
		{name: "unknown destination", fromID: "acc_1", toID: "acc_404", wantErr: domain.ErrAccountNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			err := repo.UpdatePair(context.Background(), tt.fromID, tt.toID, func(_, _ *domain.Account) error {
				called = true
				return nil
			})

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if called {
				t.Error("update must not be called for an invalid pair")
			}
		})
	}
}

func assertBalance(t *testing.T, repo *AccountRepository, id string, want int64) {
	t.Helper()

	account, err := repo.FindByID(context.Background(), id)
	if err != nil {
		t.Fatalf("find %s: %v", id, err)
	}
	if account.Balance != want {
		t.Errorf("%s balance = %d, want %d", id, account.Balance, want)
	}
}
