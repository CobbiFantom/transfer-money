# Money Transfer Usecase

This project implements a money transfer usecase for a Go backend developer assessment.

## Architecture

```text
Service -> Usecase -> Domain -> Repository -> Committer
```

- **Domain** contains the account rules. It checks the amount, account status, available funds and the maximum balance.
- **Contracts** define the repository interface, mutations and mutation plans.
- **Repository** loads accounts from memory and creates mutations with only the changed (dirty) fields.
- **Usecase** validates the request, loads both accounts, calls the domain methods and returns a mutation plan.

The service layer and committer are responsible for applying the full plan in one database transaction. Their implementation is outside the scope of this assessment.

## Design decisions

Money is stored as an `int64` value in cents. This avoids rounding errors when working with money. The domain also checks for integer overflow during deposits.

The in-memory repository returns a fresh account with a clean change tracker. Changes to this account stay local until a plan is applied. A failed transfer returns a nil plan and leaves the stored accounts unchanged.

The account constructor expects valid data. The repository uses the supplied map as its data source, so callers must keep the map and its stored accounts unchanged while the repository uses them.

Dirty fields protect other account fields from being overwritten by old data. Two transfers can still change the same balance at the same time. A real database implementation needs a transaction strategy, such as row locks or optimistic locking, to prevent lost updates.

## Running the checks

Use a Go version compatible with [go.mod](go.mod).

```bash
go build ./...
go vet ./...
go test ./... -race -count=1
go test ./... -coverpkg=./...
```

The tests use a real in-memory repository and cover successful transfers, invalid requests, missing and frozen accounts, context cancellation, insufficient funds and balance limits.

## Assessment documents

- [Original task](midd-task-1.md)
- [Review of the buggy code](REVIEW.md)
- [Answers to the assessment questions](ANSWERS.md)
