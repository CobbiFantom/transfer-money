package usecases

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/cobbifantom/transfer-money/contracts"
	"github.com/cobbifantom/transfer-money/domain"
	"github.com/cobbifantom/transfer-money/repo"
)

func TestInteractor_Execute(t *testing.T) {
	tests := []struct {
		name          string
		req           *TransferRequest
		sourceStatus  domain.AccountStatus
		destStatus    domain.AccountStatus
		cancelContext bool
		wantErr       error
		wantSource    int64
		wantDest      int64
		wantMutations []*contracts.Mutation
	}{
		{
			name:       "successful transfer",
			req:        &TransferRequest{FromAccountID: "A", ToAccountID: "B", Amount: 3000},
			wantSource: 7000,
			wantDest:   8000,
			wantMutations: []*contracts.Mutation{
				{Table: "accounts", ID: "A", Updates: map[string]interface{}{"balance": int64(7000)}},
				{Table: "accounts", ID: "B", Updates: map[string]interface{}{"balance": int64(8000)}},
			},
		},
		{
			name:       "nil request",
			wantErr:    ErrInvalidRequest,
			wantSource: 10000,
			wantDest:   5000,
		},
		{
			name:       "zero amount",
			req:        &TransferRequest{FromAccountID: "A", ToAccountID: "B", Amount: 0},
			wantErr:    domain.ErrInvalidAmount,
			wantSource: 10000,
			wantDest:   5000,
		},
		{
			name:       "negative amount",
			req:        &TransferRequest{FromAccountID: "A", ToAccountID: "B", Amount: -100},
			wantErr:    domain.ErrInvalidAmount,
			wantSource: 10000,
			wantDest:   5000,
		},
		{
			name:       "empty source ID",
			req:        &TransferRequest{ToAccountID: "B", Amount: 100},
			wantErr:    ErrInvalidRequest,
			wantSource: 10000,
			wantDest:   5000,
		},
		{
			name:       "empty destination ID",
			req:        &TransferRequest{FromAccountID: "A", Amount: 100},
			wantErr:    ErrInvalidRequest,
			wantSource: 10000,
			wantDest:   5000,
		},
		{
			name:       "same account",
			req:        &TransferRequest{FromAccountID: "A", ToAccountID: "A", Amount: 100},
			wantErr:    ErrInvalidRequest,
			wantSource: 10000,
			wantDest:   5000,
		},
		{
			name:       "insufficient funds",
			req:        &TransferRequest{FromAccountID: "A", ToAccountID: "B", Amount: 10001},
			wantErr:    domain.ErrInsufficientFunds,
			wantSource: 10000,
			wantDest:   5000,
		},
		{
			name:       "source not found",
			req:        &TransferRequest{FromAccountID: "missing", ToAccountID: "B", Amount: 100},
			wantErr:    repo.ErrAccountNotFound,
			wantSource: 10000,
			wantDest:   5000,
		},
		{
			name:       "destination not found",
			req:        &TransferRequest{FromAccountID: "A", ToAccountID: "missing", Amount: 100},
			wantErr:    repo.ErrAccountNotFound,
			wantSource: 10000,
			wantDest:   5000,
		},
		{
			name:         "source frozen",
			req:          &TransferRequest{FromAccountID: "A", ToAccountID: "B", Amount: 3000},
			sourceStatus: domain.StatusFrozen,
			wantErr:      domain.ErrAccountNotActive,
			wantSource:   10000,
			wantDest:     5000,
		},
		{
			name:       "destination frozen after withdrawal",
			req:        &TransferRequest{FromAccountID: "A", ToAccountID: "B", Amount: 3000},
			destStatus: domain.StatusFrozen,
			wantErr:    domain.ErrAccountNotActive,
			wantSource: 7000,
			wantDest:   5000,
		},
		{
			name:          "canceled context",
			req:           &TransferRequest{FromAccountID: "A", ToAccountID: "B", Amount: 3000},
			cancelContext: true,
			wantErr:       context.Canceled,
			wantSource:    10000,
			wantDest:      5000,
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
			source := domain.NewAccount("A", 10000, sourceStatus)
			dest := domain.NewAccount("B", 5000, destStatus)
			repository := repo.NewAccountRepo(map[domain.AccountID]*domain.Account{
				source.ID(): source,
				dest.ID():   dest,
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
			if err != tt.wantErr {
				t.Fatalf("expected original error %v, got %v", tt.wantErr, err)
			}

			if source.Balance() != tt.wantSource {
				t.Errorf("source balance = %d, want %d", source.Balance(), tt.wantSource)
			}
			if dest.Balance() != tt.wantDest {
				t.Errorf("destination balance = %d, want %d", dest.Balance(), tt.wantDest)
			}

			wantSourceDirty := tt.wantSource != 10000
			wantDestDirty := tt.wantDest != 5000
			if source.Changes.IsDirty("balance") != wantSourceDirty {
				t.Errorf("source balance dirty = %v, want %v", source.Changes.IsDirty("balance"), wantSourceDirty)
			}
			if dest.Changes.IsDirty("balance") != wantDestDirty {
				t.Errorf("destination balance dirty = %v, want %v", dest.Changes.IsDirty("balance"), wantDestDirty)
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
