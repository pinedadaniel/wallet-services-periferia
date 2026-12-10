package transfer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/pinedadaniel/wallet-services-periferia/internal/core/domain"
	"github.com/pinedadaniel/wallet-services-periferia/internal/repository/memory"
	"github.com/pinedadaniel/wallet-services-periferia/pkg/idgen"
)

var fixedNow = time.Date(2026, 11, 24, 10, 4, 5, 0, time.FixedZone("COT", -5*60*60))

func newUseCase(t *testing.T, accounts ...domain.Account) (*UseCase, *memory.AccountRepository) {
	t.Helper()

	repo := memory.NewAccountRepository()
	for _, account := range accounts {
		if err := repo.Save(context.Background(), account); err != nil {
			t.Fatalf("save %s: %v", account.ID, err)
		}
	}

	return New(repo, idgen.NewSequence("trf"), func() time.Time { return fixedNow }), repo
}

func TestExecuteMovesFundsAndReturnsTransfer(t *testing.T) {
	ctx := context.Background()
	uc, repo := newUseCase(t,
		domain.Account{ID: "acc_1", Owner: "Ana", Balance: 10000},
		domain.Account{ID: "acc_2", Owner: "Luis", Balance: 0},
	)

	got, err := uc.Execute(ctx, Input{FromAccountID: "acc_1", ToAccountID: "acc_2", Amount: 2500})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := domain.Transfer{
		ID:            "trf_1",
		FromAccountID: "acc_1",
		ToAccountID:   "acc_2",
		Amount:        2500,
		CreatedAt:     fixedNow.UTC(),
	}
	if got != want {
		t.Errorf("transfer = %+v, want %+v", got, want)
	}
	assertBalance(t, repo, "acc_1", 7500)
	assertBalance(t, repo, "acc_2", 2500)
}

func TestExecuteFailuresLeaveBalancesUntouched(t *testing.T) {
	tests := []struct {
		name    string
		in      Input
		wantErr error
	}{
		{name: "insufficient funds", in: Input{FromAccountID: "acc_1", ToAccountID: "acc_2", Amount: 101}, wantErr: domain.ErrInsufficientFunds},
		{name: "unknown destination", in: Input{FromAccountID: "acc_1", ToAccountID: "acc_404", Amount: 10}, wantErr: domain.ErrAccountNotFound},
		{name: "non-positive amount", in: Input{FromAccountID: "acc_1", ToAccountID: "acc_2", Amount: 0}, wantErr: domain.ErrNonPositiveAmount},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uc, repo := newUseCase(t,
				domain.Account{ID: "acc_1", Balance: 100},
				domain.Account{ID: "acc_2", Balance: 0},
			)

			if _, err := uc.Execute(context.Background(), tt.in); !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			assertBalance(t, repo, "acc_1", 100)
			assertBalance(t, repo, "acc_2", 0)
		})
	}
}

type spyRepository struct{ called bool }

func (s *spyRepository) UpdatePair(context.Context, string, string, func(from, to *domain.Account) error) error {
	s.called = true
	return nil
}

func TestExecuteValidatesInputBeforeReachingStorage(t *testing.T) {
	// Accounts do not exist: invalid input must still win over not found.
	tests := []struct {
		name    string
		in      Input
		wantErr error
	}{
		{name: "same account", in: Input{FromAccountID: "acc_404", ToAccountID: "acc_404", Amount: 10}, wantErr: domain.ErrSameAccount},
		{name: "negative amount", in: Input{FromAccountID: "acc_404", ToAccountID: "acc_405", Amount: -1}, wantErr: domain.ErrNonPositiveAmount},
		{name: "missing account id", in: Input{ToAccountID: "acc_404", Amount: 10}, wantErr: domain.ErrMissingAccountID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &spyRepository{}
			uc := New(repo, idgen.NewSequence("trf"), time.Now)

			if _, err := uc.Execute(context.Background(), tt.in); !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if repo.called {
				t.Error("storage must not be reached for invalid input")
			}
		})
	}
}

func assertBalance(t *testing.T, repo *memory.AccountRepository, id string, want int64) {
	t.Helper()

	account, err := repo.FindByID(context.Background(), id)
	if err != nil {
		t.Fatalf("find %s: %v", id, err)
	}
	if account.Balance != want {
		t.Errorf("%s balance = %d, want %d", id, account.Balance, want)
	}
}
