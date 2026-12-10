package domain

import (
	"strings"
	"time"
)

type Transfer struct {
	ID            string
	FromAccountID string
	ToAccountID   string
	Amount        int64
	CreatedAt     time.Time
}

// ValidateTransfer checks the rules that do not depend on account state.
// Running it before storage makes invalid input win over missing accounts.
func ValidateTransfer(fromID, toID string, amount int64) error {
	if strings.TrimSpace(fromID) == "" || strings.TrimSpace(toID) == "" {
		return ErrMissingAccountID
	}
	if amount <= 0 {
		return ErrNonPositiveAmount
	}
	if fromID == toID {
		return ErrSameAccount
	}

	return nil
}
