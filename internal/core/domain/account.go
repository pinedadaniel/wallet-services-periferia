package domain

import (
	"math"
	"strings"
)

// Account is a wallet account. Balance is expressed in cents to avoid
// floating point rounding errors.
type Account struct {
	ID      string
	Owner   string
	Balance int64
}

// ValidateAccount checks the rules an account must satisfy on creation.
// It lets callers reject invalid input before reserving resources such as
// a new ID.
func ValidateAccount(owner string, initialBalance int64) error {
	if strings.TrimSpace(owner) == "" {
		return ErrEmptyOwner
	}
	if initialBalance < 0 {
		return ErrNegativeInitialBalance
	}

	return nil
}

// NewAccount validates the input and builds an account.
func NewAccount(id, owner string, initialBalance int64) (Account, error) {
	if err := ValidateAccount(owner, initialBalance); err != nil {
		return Account{}, err
	}

	return Account{ID: id, Owner: owner, Balance: initialBalance}, nil
}

// MoveFunds debits amount from one account and credits it to the other.
//
// Every rule is checked before any balance is modified, so on error both
// accounts are left untouched: the movement is all or nothing.
func MoveFunds(from, to *Account, amount int64) error {
	if err := ValidateTransfer(from.ID, to.ID, amount); err != nil {
		return err
	}
	if from.Balance < amount {
		return ErrInsufficientFunds
	}
	if to.Balance > math.MaxInt64-amount {
		return ErrBalanceOverflow
	}

	from.Balance -= amount
	to.Balance += amount

	return nil
}
