// Package memory provides concurrency-safe in-memory repositories.
package memory

import (
	"context"
	"sync"

	"github.com/pinedadaniel/wallet-service/internal/core/domain"
)

// accountEntry guards a single account with its own lock, so operations on
// unrelated accounts never contend with each other.
type accountEntry struct {
	mu      sync.Mutex
	account domain.Account
}

// AccountRepository stores accounts in memory.
//
// Locking has two levels: index guards the map itself (which accounts exist)
// and each accountEntry guards its balance. Entries are never removed, so a
// pointer obtained from the index stays valid after releasing the index lock.
type AccountRepository struct {
	index    sync.RWMutex
	accounts map[string]*accountEntry
}

// NewAccountRepository returns an empty repository.
func NewAccountRepository() *AccountRepository {
	return &AccountRepository{accounts: make(map[string]*accountEntry)}
}

// Save stores a new account.
func (r *AccountRepository) Save(_ context.Context, account domain.Account) error {
	r.index.Lock()
	defer r.index.Unlock()

	r.accounts[account.ID] = &accountEntry{account: account}

	return nil
}

// FindByID returns a snapshot of the account.
func (r *AccountRepository) FindByID(_ context.Context, id string) (domain.Account, error) {
	entry, ok := r.lookup(id)
	if !ok {
		return domain.Account{}, domain.ErrAccountNotFound
	}

	entry.mu.Lock()
	defer entry.mu.Unlock()

	return entry.account, nil
}

// UpdatePair atomically updates two accounts.
//
// Both accounts are locked for the whole operation and update receives
// copies of them; the copies are written back only if update succeeds, so
// either both changes are persisted or none is.
//
// Locks are always acquired in ascending ID order. Two concurrent transfers
// in opposite directions (A->B and B->A) therefore request the locks in the
// same order and cannot deadlock.
func (r *AccountRepository) UpdatePair(
	_ context.Context,
	fromID, toID string,
	update func(from, to *domain.Account) error,
) error {
	// Locking the same mutex twice would deadlock; reject it defensively
	// even though callers are expected to validate it first.
	if fromID == toID {
		return domain.ErrSameAccount
	}

	from, ok := r.lookup(fromID)
	if !ok {
		return domain.ErrAccountNotFound
	}
	to, ok := r.lookup(toID)
	if !ok {
		return domain.ErrAccountNotFound
	}

	first, second := from, to
	if toID < fromID {
		first, second = to, from
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()

	fromCopy, toCopy := from.account, to.account
	if err := update(&fromCopy, &toCopy); err != nil {
		return err
	}
	from.account, to.account = fromCopy, toCopy

	return nil
}

func (r *AccountRepository) lookup(id string) (*accountEntry, bool) {
	r.index.RLock()
	defer r.index.RUnlock()

	entry, ok := r.accounts[id]

	return entry, ok
}
