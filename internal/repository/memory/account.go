// Package memory provides concurrency-safe in-memory repositories.
package memory

import (
	"context"
	"sync"

	"github.com/pinedadaniel/wallet-services-periferia/internal/core/domain"
)

// One lock per account, so operations on unrelated accounts never contend.
type accountEntry struct {
	mu      sync.Mutex
	account domain.Account
}

// Locking has two levels: index guards the map (which accounts exist) and
// each entry guards its own balance. Entries are never removed, so a pointer
// read from the index stays valid after releasing the index lock.
type AccountRepository struct {
	index    sync.RWMutex
	accounts map[string]*accountEntry
}

func NewAccountRepository() *AccountRepository {
	return &AccountRepository{accounts: make(map[string]*accountEntry)}
}

func (r *AccountRepository) Save(_ context.Context, account domain.Account) error {
	r.index.Lock()
	defer r.index.Unlock()

	r.accounts[account.ID] = &accountEntry{account: account}

	return nil
}

func (r *AccountRepository) FindByID(_ context.Context, id string) (domain.Account, error) {
	entry, ok := r.lookup(id)
	if !ok {
		return domain.Account{}, domain.ErrAccountNotFound
	}

	entry.mu.Lock()
	defer entry.mu.Unlock()

	return entry.account, nil
}

// UpdatePair atomically updates two accounts. update works on copies that
// are written back only if it succeeds: both changes are persisted or none.
//
// Locks are always taken in ascending ID order, so concurrent transfers in
// opposite directions (A->B and B->A) cannot deadlock.
func (r *AccountRepository) UpdatePair(
	_ context.Context,
	fromID, toID string,
	update func(from, to *domain.Account) error,
) error {
	// Locking the same mutex twice would deadlock.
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
