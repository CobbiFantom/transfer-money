// Package repo provides an in-memory account repository.
package repo

import (
	"context"

	"github.com/cobbifantom/transfer-money/contracts"
	"github.com/cobbifantom/transfer-money/domain"
)

// AccountRepo stores accounts in memory.
type AccountRepo struct {
	accounts map[domain.AccountID]*domain.Account
}

var _ contracts.AccountRepository = (*AccountRepo)(nil)

// NewAccountRepo creates a repository with the given accounts.
// Callers must not change the supplied map or its accounts while the repository uses them.
func NewAccountRepo(accounts map[domain.AccountID]*domain.Account) *AccountRepo {
	return &AccountRepo{accounts: accounts}
}

// UpdateMut prepares a mutation for known dirty fields.
// Unknown fields are ignored. It returns nil when there are no known changes.
func (r *AccountRepo) UpdateMut(account *domain.Account) *contracts.Mutation {
	dirtyFields := account.Changes.DirtyFields()
	if len(dirtyFields) == 0 {
		return nil
	}
	updates := make(map[string]interface{})

	for _, field := range dirtyFields {
		switch field {
		case domain.FieldBalance:
			updates[field] = account.Balance()
		case domain.FieldStatus:
			updates[field] = account.Status()
		}
	}
	if len(updates) == 0 {
		return nil
	}

	return &contracts.Mutation{
		Table:   "accounts",
		ID:      string(account.ID()),
		Updates: updates,
	}
}

// Retrieve returns a fresh account with a clean change tracker.
// It returns an error when the context is canceled or the account is missing.
func (r *AccountRepo) Retrieve(ctx context.Context, id domain.AccountID) (*domain.Account, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	acc, ok := r.accounts[id]
	if !ok || acc == nil {
		return nil, domain.ErrAccountNotFound
	}
	return domain.NewAccount(acc.ID(), acc.Balance(), acc.Status()), nil
}
