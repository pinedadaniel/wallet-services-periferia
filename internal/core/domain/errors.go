package domain

// Kind lets outer layers handle a whole family of errors (e.g. map it to an
// HTTP status) without knowing each individual error.
type Kind int

const (
	KindInvalidInput Kind = iota + 1
	KindNotFound
	// KindRuleViolation: well-formed request that the current state cannot
	// satisfy, such as insufficient funds.
	KindRuleViolation
)

// Error messages are safe to show to clients.
type Error struct {
	Kind    Kind
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

var (
	ErrEmptyOwner             = &Error{Kind: KindInvalidInput, Message: "owner must not be empty"}
	ErrNegativeInitialBalance = &Error{Kind: KindInvalidInput, Message: "initial_balance must not be negative"}
	ErrMissingAccountID       = &Error{Kind: KindInvalidInput, Message: "from_account_id and to_account_id are required"}
	ErrNonPositiveAmount      = &Error{Kind: KindInvalidInput, Message: "amount must be greater than zero"}
	ErrSameAccount            = &Error{Kind: KindInvalidInput, Message: "from_account_id and to_account_id must be different"}

	ErrAccountNotFound = &Error{Kind: KindNotFound, Message: "account not found"}

	ErrInsufficientFunds = &Error{Kind: KindRuleViolation, Message: "insufficient funds in source account"}
	ErrBalanceOverflow   = &Error{Kind: KindRuleViolation, Message: "destination balance would overflow"}
)
