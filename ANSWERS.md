# Answers

## Q1. What happens if Withdraw succeeds but Deposit fails?

Suppose account A is active and account B is frozen. We try to transfer 3,000 cents from A to B.

| Working account | Balance before | Balance after | Status | Dirty fields after |
|---|---:|---:|---|---|
| A (source) | 10,000 | 7,000 | Active | balance |
| B (destination) | 5,000 | 5,000 | Frozen | None |

`source.Withdraw(3000)` succeeds. It reduces the balance of A and marks the balance as dirty. Then `dest.Deposit(3000)` fails because B is frozen.

The usecase returns:

```go
return nil, domain.ErrAccountNotActive
```

The returned plan is `nil`. The usecase stops before it creates the mutations.

In my implementation, `Retrieve()` returns a new account object with a clean change tracker. Both working accounts are separate from the accounts stored in the repository. The stored balance of A is still 10,000 cents, and the stored balance of B is still 5,000 cents. Both stored change trackers are empty.

The failed transfer has no effect on the stored accounts.

## Q2. Why is applying mutations one at a time a problem?

Suppose A has 10,000 cents and B has 5,000 cents. A transfer of 3,000 cents requires two updates.

1. The first update reduces the balance of A to 7,000 cents.
2. The second update should increase the balance of B to 8,000 cents.
3. The second update fails because of a database error.

If the first update was already saved, A loses 3,000 cents and B receives nothing.

Both updates must run in one database transaction. If both succeed, the service layer commits the transaction. If either update fails, the service layer rolls back the transaction. Both balances then remain at their original values.

This is called atomicity. All parts of the transfer succeed together or the entire operation fails.

## Q3. Why should UpdateMut include only dirty fields?

Two operations can change different fields of the same account at the same time.

For example:

1. A transfer reads an account with a balance of 10,000 cents and an active status.
2. An administrator freezes the account.
3. The transfer prepares a new balance of 7,000 cents.

If the transfer saves both the balance and the old active status, it can overwrite the new frozen status. This is a lost update.

With dirty fields, the mutation contains only the balance:

```go
Updates: map[string]interface{}{
    FieldBalance: int64(7000),
}
```

The latest account status is preserved.

Dirty fields protect other columns, but two transfers can still overwrite the same balance. For example, both transfers read 10,000 cents. One calculates 7,000, and the other calculates 8,000. If both save their results, the final balance may be 8,000 instead of 5,000.

This can be prevented by optimistic locking with a version field, row locks with `SELECT ... FOR UPDATE`, or an atomic balance update such as `balance = balance - ?` with the required balance and status checks.

## Q4. What is wrong with always including all fields in UpdateMut?

- **Lost update:** An administrator freezes an account, but a transfer saves the old `status = active`. This can make the account active again and create a security problem.
- **Unnecessary updates:** A mutation is always created, even when nothing changes. This can cause extra database writes, triggers and audit records.
- **Missing information:** The example has no `Table` or `ID`, so the committer cannot identify the account to update.

Dirty fields prevent unnecessary updates and protect fields that the current operation did not change.
