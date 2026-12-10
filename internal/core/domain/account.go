package domain

import (
	"math"
	"strings"
)

// Balance is stored in cents to avoid floating point rounding errors.
type Account struct {
	ID      string
	Owner   string
	Balance int64
}

// ValidateAccount is exposed so callers can reject invalid input before
// reserving resources such as a new ID.
func ValidateAccount(owner string, initialBalance int64) error {
	if strings.TrimSpace(owner) == "" {
		return ErrEmptyOwner
	}
	if initialBalance < 0 {
		return ErrNegativeInitialBalance
	}

	return nil
}

func NewAccount(id, owner string, initialBalance int64) (Account, error) {
	if err := ValidateAccount(owner, initialBalance); err != nil {
		return Account{}, err
	}

	return Account{ID: id, Owner: owner, Balance: initialBalance}, nil
}

// MoveFunds checks every rule before modifying any balance, so on error both
// accounts are left untouched.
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
