package transfer

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/cobbifantom/transfer-money/contracts"
	"github.com/cobbifantom/transfer-money/domain"
	"github.com/cobbifantom/transfer-money/repo"
)

func TestInteractor_Execute(t *testing.T) {
	const (
		initialSourceBalance int64 = 10000
		initialDestBalance   int64 = 5000
		transferAmount       int64 = 3000
		smallTransferAmount  int64 = 100
	)

	tests := []struct {
		name          string
		req           *Request
		sourceStatus  domain.AccountStatus
		destStatus    domain.AccountStatus
		destNearLimit bool
		cancelContext bool
		wantErr       error
		wantMutations []*contracts.Mutation
	}{
		{
			name: "successful transfer",
			req:  &Request{FromAccountID: "A", ToAccountID: "B", Amount: transferAmount},
			wantMutations: []*contracts.Mutation{
				{Table: "accounts", ID: "A", Updates: map[string]interface{}{domain.FieldBalance: initialSourceBalance - transferAmount}},
				{Table: "accounts", ID: "B", Updates: map[string]interface{}{domain.FieldBalance: initialDestBalance + transferAmount}},
			},
		},
		{
			name: "transfer entire source balance",
			req:  &Request{FromAccountID: "A", ToAccountID: "B", Amount: initialSourceBalance},
			wantMutations: []*contracts.Mutation{
				{Table: "accounts", ID: "A", Updates: map[string]interface{}{domain.FieldBalance: int64(0)}},
				{Table: "accounts", ID: "B", Updates: map[string]interface{}{domain.FieldBalance: initialDestBalance + initialSourceBalance}},
			},
		},
		{
			name:          "destination reaches maximum balance",
			req:           &Request{FromAccountID: "A", ToAccountID: "B", Amount: transferAmount},
			destNearLimit: true,
			wantMutations: []*contracts.Mutation{
				{Table: "accounts", ID: "A", Updates: map[string]interface{}{domain.FieldBalance: initialSourceBalance - transferAmount}},
				{Table: "accounts", ID: "B", Updates: map[string]interface{}{domain.FieldBalance: int64(math.MaxInt64)}},
			},
		},
		{
			name:          "destination balance overflow",
			req:           &Request{FromAccountID: "A", ToAccountID: "B", Amount: transferAmount + 1},
			destNearLimit: true,
			wantErr:       domain.ErrBalanceOverflow,
		},
		{
			name:    "nil request",
			wantErr: ErrInvalidRequest,
		},
		{
			name:    "zero amount",
			req:     &Request{FromAccountID: "A", ToAccountID: "B", Amount: 0},
			wantErr: domain.ErrInvalidAmount,
		},
		{
			name:    "negative amount",
			req:     &Request{FromAccountID: "A", ToAccountID: "B", Amount: -smallTransferAmount},
			wantErr: domain.ErrInvalidAmount,
		},
		{
			name:    "empty source ID",
			req:     &Request{ToAccountID: "B", Amount: smallTransferAmount},
			wantErr: ErrEmptyAccount,
		},
		{
			name:    "empty destination ID",
			req:     &Request{FromAccountID: "A", Amount: smallTransferAmount},
			wantErr: ErrEmptyAccount,
		},
		{
			name:    "same account",
			req:     &Request{FromAccountID: "A", ToAccountID: "A", Amount: smallTransferAmount},
			wantErr: ErrSameAccount,
		},
		{
			name:    "insufficient funds",
			req:     &Request{FromAccountID: "A", ToAccountID: "B", Amount: initialSourceBalance + 1},
			wantErr: domain.ErrInsufficientFunds,
		},
		{
			name:    "source not found",
			req:     &Request{FromAccountID: "missing", ToAccountID: "B", Amount: smallTransferAmount},
			wantErr: domain.ErrAccountNotFound,
		},
		{
			name:    "nil account in repository",
			req:     &Request{FromAccountID: "A", ToAccountID: "nil", Amount: smallTransferAmount},
			wantErr: domain.ErrAccountNotFound,
		},
		{
			name:    "destination not found",
			req:     &Request{FromAccountID: "A", ToAccountID: "missing", Amount: smallTransferAmount},
			wantErr: domain.ErrAccountNotFound,
		},
		{
			name:         "source frozen",
			req:          &Request{FromAccountID: "A", ToAccountID: "B", Amount: transferAmount},
			sourceStatus: domain.StatusFrozen,
			wantErr:      domain.ErrAccountNotActive,
		},
		{
			name:       "destination frozen after withdrawal",
			req:        &Request{FromAccountID: "A", ToAccountID: "B", Amount: transferAmount},
			destStatus: domain.StatusFrozen,
			wantErr:    domain.ErrAccountNotActive,
		},
		{
			name:          "canceled context",
			req:           &Request{FromAccountID: "A", ToAccountID: "B", Amount: transferAmount},
			cancelContext: true,
			wantErr:       context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sourceStatus := tt.sourceStatus
			if sourceStatus == "" {
				sourceStatus = domain.StatusActive
			}
			destStatus := tt.destStatus
			if destStatus == "" {
				destStatus = domain.StatusActive
			}

			// Each case gets fresh accounts and a real in-memory repository.
			source := domain.NewAccount("A", initialSourceBalance, sourceStatus)
			destBalance := initialDestBalance
			if tt.destNearLimit {
				destBalance = math.MaxInt64 - transferAmount
			}
			dest := domain.NewAccount("B", destBalance, destStatus)
			repository := repo.NewAccountRepo(map[domain.AccountID]*domain.Account{
				source.ID(): source,
				dest.ID():   dest,
				"nil":       nil,
			})
			interactor := NewInteractor(repository)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.cancelContext {
				cancel()
			}

			plan, err := interactor.Execute(ctx, tt.req)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			// The usecase must return the original error.
			if err != tt.wantErr {
				t.Fatalf("expected original error %v, got %v", tt.wantErr, err)
			}

			// The repository keeps the stored accounts unchanged.
			if source.Balance() != initialSourceBalance {
				t.Errorf("stored source balance = %d, want %d", source.Balance(), initialSourceBalance)
			}
			if dest.Balance() != destBalance {
				t.Errorf("stored destination balance = %d, want %d", dest.Balance(), destBalance)
			}
			if fields := source.Changes.DirtyFields(); len(fields) != 0 {
				t.Errorf("stored source dirty fields = %v, want none", fields)
			}
			if fields := dest.Changes.DirtyFields(); len(fields) != 0 {
				t.Errorf("stored destination dirty fields = %v, want none", fields)
			}

			if tt.wantErr != nil {
				if plan != nil {
					t.Errorf("plan = %v, want nil", plan)
				}
				return
			}

			if plan == nil {
				t.Fatal("expected a non-nil plan")
			}
			if !reflect.DeepEqual(plan.Mutations(), tt.wantMutations) {
				t.Errorf("mutations = %#v, want %#v", plan.Mutations(), tt.wantMutations)
			}
		})
	}
}
