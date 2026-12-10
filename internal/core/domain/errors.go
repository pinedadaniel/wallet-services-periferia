package domain

// Kind classifies domain errors so outer layers can react to a whole family
// of failures (for example, mapping them to an HTTP status) without knowing
// every individual error.
type Kind int

const (
	// KindInvalidInput means the request itself is malformed or violates a
	// basic invariant, regardless of the current state of the system.
	KindInvalidInput Kind = iota + 1
	// KindNotFound means a referenced entity does not exist.
	KindNotFound
	// KindRuleViolation means the request is well formed but cannot be
	// fulfilled given the current state (for example, insufficient funds).
	KindRuleViolation
)

// Error is a domain error with a stable, client-safe message.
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
	ErrNonPositiveAmount      = &Error{Kind: KindInvalidInput, Message: "amount must be greater than zero"}
	ErrSameAccount            = &Error{Kind: KindInvalidInput, Message: "from_account_id and to_account_id must be different"}

	ErrAccountNotFound = &Error{Kind: KindNotFound, Message: "account not found"}

	ErrInsufficientFunds = &Error{Kind: KindRuleViolation, Message: "insufficient funds in source account"}
	ErrBalanceOverflow   = &Error{Kind: KindRuleViolation, Message: "destination balance would overflow"}
)
