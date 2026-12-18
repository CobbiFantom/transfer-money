// Package transfer prepares money transfers between accounts.
package transfer

import (
	"context"
	"errors"

	"github.com/cobbifantom/transfer-money/contracts"
	"github.com/cobbifantom/transfer-money/domain"
)

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrSameAccount    = errors.New("same account")
	ErrEmptyAccount   = errors.New("empty account")
)

// Request contains the account IDs and the amount to transfer.
type Request struct {
	FromAccountID domain.AccountID
	ToAccountID   domain.AccountID
	Amount        int64
}

// Interactor prepares a transfer using an account repository.
type Interactor struct {
	repo contracts.AccountRepository
}

// NewInteractor creates a transfer usecase with the given repository.
func NewInteractor(repo contracts.AccountRepository) *Interactor {
	return &Interactor{repo: repo}
}

// Execute validates a transfer and returns its mutation plan.
// The service layer applies the plan later.
func (uc *Interactor) Execute(ctx context.Context, req *Request) (*contracts.Plan, error) {
	// 1. Validate request
	switch {
	case req == nil:
		return nil, ErrInvalidRequest
	case req.Amount <= 0:
		return nil, domain.ErrInvalidAmount
	case req.FromAccountID == "" || req.ToAccountID == "":
		return nil, ErrEmptyAccount
	case req.FromAccountID == req.ToAccountID:
		return nil, ErrSameAccount
	}

	// 2. Retrieve both accounts
	source, err := uc.repo.Retrieve(ctx, req.FromAccountID)
	if err != nil {
		return nil, err
	}
	dest, err := uc.repo.Retrieve(ctx, req.ToAccountID)
	if err != nil {
		return nil, err
	}

	// 3. Call domain methods (Withdraw from source, Deposit to dest)
	if err := source.Withdraw(req.Amount); err != nil {
		return nil, err
	}
	if err := dest.Deposit(req.Amount); err != nil {
		return nil, err
	}

	// 4. Get mutations FROM repository
	sourceMut := uc.repo.UpdateMut(source)
	destMut := uc.repo.UpdateMut(dest)

	// 5. Return plan (NOT applying)
	plan := contracts.NewPlan()
	plan.Add(sourceMut)
	plan.Add(destMut)
	return plan, nil
}
