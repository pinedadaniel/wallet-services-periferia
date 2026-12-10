package domain

import (
	"errors"
	"math"
	"testing"
)

func TestNewAccount(t *testing.T) {
	tests := []struct {
		name           string
		owner          string
		initialBalance int64
		wantErr        error
	}{
		{name: "valid account", owner: "Ana", initialBalance: 10000},
		{name: "zero initial balance is allowed", owner: "Ana", initialBalance: 0},
		{name: "empty owner", owner: "", initialBalance: 100, wantErr: ErrEmptyOwner},
		{name: "blank owner", owner: "   ", initialBalance: 100, wantErr: ErrEmptyOwner},
		{name: "negative initial balance", owner: "Ana", initialBalance: -1, wantErr: ErrNegativeInitialBalance},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := NewAccount("acc_1", tt.owner, tt.initialBalance)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			want := Account{ID: "acc_1", Owner: tt.owner, Balance: tt.initialBalance}
			if account != want {
				t.Errorf("account = %+v, want %+v", account, want)
			}
		})
	}
}

func TestMoveFunds(t *testing.T) {
	tests := []struct {
		name     string
		from     Account
		to       Account
		amount   int64
		wantErr  error
		wantFrom int64
		wantTo   int64
	}{
		{
			name:     "moves funds",
			from:     Account{ID: "acc_1", Balance: 10000},
			to:       Account{ID: "acc_2", Balance: 500},
			amount:   2500,
			wantFrom: 7500,
			wantTo:   3000,
		},
		{
			name:     "allows emptying the source account",
			from:     Account{ID: "acc_1", Balance: 100},
			to:       Account{ID: "acc_2", Balance: 0},
			amount:   100,
			wantFrom: 0,
			wantTo:   100,
		},
		{
			name:     "insufficient funds",
			from:     Account{ID: "acc_1", Balance: 100},
			to:       Account{ID: "acc_2", Balance: 0},
			amount:   101,
			wantErr:  ErrInsufficientFunds,
			wantFrom: 100,
			wantTo:   0,
		},
		{
			name:     "zero amount",
			from:     Account{ID: "acc_1", Balance: 100},
			to:       Account{ID: "acc_2", Balance: 0},
			amount:   0,
			wantErr:  ErrNonPositiveAmount,
			wantFrom: 100,
			wantTo:   0,
		},
		{
			name:     "negative amount",
			from:     Account{ID: "acc_1", Balance: 100},
			to:       Account{ID: "acc_2", Balance: 0},
			amount:   -50,
			wantErr:  ErrNonPositiveAmount,
			wantFrom: 100,
			wantTo:   0,
		},
		{
			name:     "same account",
			from:     Account{ID: "acc_1", Balance: 100},
			to:       Account{ID: "acc_1", Balance: 100},
			amount:   10,
			wantErr:  ErrSameAccount,
			wantFrom: 100,
			wantTo:   100,
		},
		{
			name:     "destination overflow",
			from:     Account{ID: "acc_1", Balance: 10},
			to:       Account{ID: "acc_2", Balance: math.MaxInt64 - 5},
			amount:   10,
			wantErr:  ErrBalanceOverflow,
			wantFrom: 10,
			wantTo:   math.MaxInt64 - 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to := tt.from, tt.to

			err := MoveFunds(&from, &to, tt.amount)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if from.Balance != tt.wantFrom || to.Balance != tt.wantTo {
				t.Errorf("balances = (%d, %d), want (%d, %d)", from.Balance, to.Balance, tt.wantFrom, tt.wantTo)
			}
		})
	}
}
