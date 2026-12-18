// Package contracts defines repository interfaces and mutation plans.
package contracts

import (
	"context"

	"github.com/cobbifantom/transfer-money/domain"
)

// AccountRepository loads accounts and prepares their changes.
type AccountRepository interface {
	// Retrieve loads an independent account for the current operation.
	Retrieve(ctx context.Context, id domain.AccountID) (*domain.Account, error)
	// UpdateMut returns a mutation for changed fields, or nil when there are no changes.
	UpdateMut(account *domain.Account) *Mutation
}

// Mutation describes changes to a single database record.
type Mutation struct {
	Table   string
	ID      string
	Updates map[string]interface{}
}

// Plan holds mutations that will be applied together.
type Plan struct {
	mutations []*Mutation
}

// NewPlan creates an empty mutation plan.
func NewPlan() *Plan {
	return &Plan{}
}

// Mutations returns the mutations in the order they were added.
func (p *Plan) Mutations() []*Mutation {
	return p.mutations
}

// Add appends a mutation if it is not nil.
func (p *Plan) Add(m *Mutation) {
	if m != nil {
		p.mutations = append(p.mutations, m)
	}
}
