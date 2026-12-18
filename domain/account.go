// Package domain contains account data and business rules.
package domain

import (
	"errors"
	"math"
)

// AccountID is the unique ID of an account.
type AccountID string

// AccountStatus describes the current state of an account.
type AccountStatus string

// Account errors describe why an account operation failed.
var (
	ErrInvalidAmount     = errors.New("invalid amount")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrAccountNotActive  = errors.New("account not active")
	ErrBalanceOverflow   = errors.New("account balance overflow")
	ErrAccountNotFound   = errors.New("account not found")
)

const (
	// StatusActive allows deposits and withdrawals.
	StatusActive AccountStatus = "active"
	// StatusFrozen blocks deposits and withdrawals.
	StatusFrozen AccountStatus = "frozen"
)

const (
	// FieldBalance is the name of the balance field.
	FieldBalance = "balance"
	// FieldStatus is the name of the status field.
	FieldStatus = "status"
)

// ChangeTracker records which fields have changed.
type ChangeTracker struct {
	dirty map[string]struct{}
}

// MarkDirty marks a field as changed.
func (ct *ChangeTracker) MarkDirty(field string) {
	if ct.dirty == nil {
		ct.dirty = make(map[string]struct{})
	}
	ct.dirty[field] = struct{}{}
}

// IsDirty reports whether a field has changed.
func (ct *ChangeTracker) IsDirty(field string) bool {
	_, ok := ct.dirty[field]
	return ok
}

// DirtyFields returns the names of all changed fields in any order.
func (ct *ChangeTracker) DirtyFields() []string {
	keys := make([]string, 0, len(ct.dirty))
	for key := range ct.dirty {
		keys = append(keys, key)
	}
	return keys
}

// Account holds a balance in cents and tracks its changes.
type Account struct {
	id      AccountID
	balance int64 // cents
	status  AccountStatus
	Changes ChangeTracker
}

// Withdraw removes money from an active account with enough funds.
// It marks the balance as changed on success.
func (a *Account) Withdraw(amount int64) error {
	switch {
	case amount <= 0:
		return ErrInvalidAmount
	case a.status != StatusActive:
		return ErrAccountNotActive
	case a.balance < amount:
		return ErrInsufficientFunds
	}
	a.balance -= amount
	a.Changes.MarkDirty(FieldBalance)
	return nil
}

// Deposit adds money to an active account and checks the balance limit.
// It marks the balance as changed on success.
func (a *Account) Deposit(amount int64) error {
	switch {
	case amount <= 0:
		return ErrInvalidAmount
	case a.status != StatusActive:
		return ErrAccountNotActive
	case a.balance > math.MaxInt64-amount:
		return ErrBalanceOverflow
	}
	a.balance += amount
	a.Changes.MarkDirty(FieldBalance)
	return nil
}

// NewAccount creates an account with a clean change tracker.
// It expects a valid ID, a non-negative balance and a known status.
func NewAccount(id AccountID, balance int64, status AccountStatus) *Account {
	return &Account{
		id:      id,
		balance: balance,
		status:  status,
		Changes: ChangeTracker{},
	}
}

// ID returns the account ID.
func (a *Account) ID() AccountID {
	return a.id
}

// Balance returns the balance in cents.
func (a *Account) Balance() int64 {
	return a.balance
}

// Status returns the current account status.
func (a *Account) Status() AccountStatus {
	return a.status
}
