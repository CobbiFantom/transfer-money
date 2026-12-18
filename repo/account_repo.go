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
func NewAccountRepo(account map[domain.AccountID]*domain.Account) *AccountRepo {
	return &AccountRepo{accounts: account}
}

// UpdateMut prepares a mutation for known dirty fields.
// It returns nil when there are no such fields.
func (r *AccountRepo) UpdateMut(account *domain.Account) *contracts.Mutation {
	dirtyFields := account.Changes.DirtyFields() // Included dirty fields only
	if len(dirtyFields) == 0 {                   // Return nil if nothing changed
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
	if !ok {
		return nil, domain.ErrAccountNotFound
	}
	return domain.NewAccount(acc.ID(), acc.Balance(), acc.Status()), nil
}
