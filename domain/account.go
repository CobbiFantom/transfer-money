package domain

import (
	"errors"
	"math"
)

type AccountID string
type AccountStatus string

var (
	ErrInvalidAmount     = errors.New("invalid amount")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrAccountNotActive  = errors.New("account not active")
	ErrBalanceOverflow   = errors.New("account balance overflow")
	ErrAccountNotFound   = errors.New("account not found")
)

const (
	StatusActive AccountStatus = "active"
	StatusFrozen AccountStatus = "frozen"
)

const (
	FieldBalance = "balance"
	FieldStatus  = "status"
)

type ChangeTracker struct {
	dirty map[string]struct{}
}

func (ct *ChangeTracker) MarkDirty(field string) {
	if ct.dirty == nil {
		ct.dirty = make(map[string]struct{})
	}
	ct.dirty[field] = struct{}{}
}
func (ct *ChangeTracker) IsDirty(field string) bool {
	_, ok := ct.dirty[field]
	return ok
}

func (ct *ChangeTracker) DirtyFields() []string {
	keys := make([]string, 0, len(ct.dirty))
	for key := range ct.dirty {
		keys = append(keys, key)
	}
	return keys
}

type Account struct {
	id      AccountID
	balance int64 // cents
	status  AccountStatus
	Changes ChangeTracker
}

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

func NewAccount(id AccountID, balance int64, status AccountStatus) *Account {
	return &Account{
		id:      id,
		balance: balance,
		status:  status,
		Changes: ChangeTracker{},
	}
}

func (a *Account) ID() AccountID {
	return a.id
}
func (a *Account) Balance() int64 {
	return a.balance
}
func (a *Account) Status() AccountStatus {
	return a.status
}
