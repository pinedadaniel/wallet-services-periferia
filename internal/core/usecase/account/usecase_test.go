package account

import (
	"context"
	"errors"
	"testing"

	"github.com/pinedadaniel/wallet-services-periferia/internal/core/domain"
	"github.com/pinedadaniel/wallet-services-periferia/internal/repository/memory"
	"github.com/pinedadaniel/wallet-services-periferia/pkg/idgen"
)

func TestCreateAndGet(t *testing.T) {
	ctx := context.Background()
	uc := New(memory.NewAccountRepository(), idgen.NewSequence("acc"))

	created, err := uc.Create(ctx, CreateInput{Owner: "Ana", InitialBalance: 10000})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	want := domain.Account{ID: "acc_1", Owner: "Ana", Balance: 10000}
	if created != want {
		t.Fatalf("created = %+v, want %+v", created, want)
	}

	got, err := uc.Get(ctx, "acc_1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != want {
		t.Errorf("got = %+v, want %+v", got, want)
	}
}

func TestCreateRejectsInvalidInputWithoutConsumingID(t *testing.T) {
	ctx := context.Background()
	uc := New(memory.NewAccountRepository(), idgen.NewSequence("acc"))

	if _, err := uc.Create(ctx, CreateInput{Owner: "", InitialBalance: 100}); !errors.Is(err, domain.ErrEmptyOwner) {
		t.Fatalf("error = %v, want %v", err, domain.ErrEmptyOwner)
	}
	if _, err := uc.Create(ctx, CreateInput{Owner: "Ana", InitialBalance: -1}); !errors.Is(err, domain.ErrNegativeInitialBalance) {
		t.Fatalf("error = %v, want %v", err, domain.ErrNegativeInitialBalance)
	}

	created, err := uc.Create(ctx, CreateInput{Owner: "Ana", InitialBalance: 0})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID != "acc_1" {
		t.Errorf("id = %q, want %q", created.ID, "acc_1")
	}
}

func TestGetUnknownAccount(t *testing.T) {
	uc := New(memory.NewAccountRepository(), idgen.NewSequence("acc"))

	if _, err := uc.Get(context.Background(), "acc_404"); !errors.Is(err, domain.ErrAccountNotFound) {
		t.Errorf("error = %v, want %v", err, domain.ErrAccountNotFound)
	}
}
