package domain

import "time"

// Transfer is the record of a completed movement of funds between accounts.
type Transfer struct {
	ID            string
	FromAccountID string
	ToAccountID   string
	Amount        int64
	CreatedAt     time.Time
}

// ValidateTransfer checks the rules that do not depend on account state.
// Running it before touching storage guarantees that invalid requests are
// rejected as such even when the referenced accounts do not exist.
func ValidateTransfer(fromID, toID string, amount int64) error {
	if amount <= 0 {
		return ErrNonPositiveAmount
	}
	if fromID == toID {
		return ErrSameAccount
	}

	return nil
}
