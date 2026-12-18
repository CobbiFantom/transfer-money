# Code Review

The following issues are present in the buggy transfer usecase from the assessment.

## 1. Repository errors are ignored

The code uses `_` instead of checking the errors returned by `Retrieve()`. If an account does not exist or another error happens, the returned account may be nil. Accessing its fields can cause a panic.

**Fix:** Check the error after each repository call and return it before continuing.

## 2. Request validation is missing

The code accesses the request without checking if it is nil. It also accepts an amount of zero or less, empty account IDs and transfers to the same account.

A nil request can cause a panic. A negative amount can move money in the opposite direction, and an invalid ID can cause unnecessary repository calls.

**Fix:** Validate the request before calling the repository or domain methods.

## 3. The account fields are accessed directly

The usecase changes `source.balance` and `dest.balance` directly. It also reads `source.id` and `dest.id`.

These fields are private. When the usecase and the domain are in separate packages, this code will fail to compile. Direct balance changes also bypass the domain rules and change tracker.

**Fix:** Use `Withdraw()` and `Deposit()` to change balances. Use public getters when account information is needed.

## 4. The source balance is not checked

The source account may have less money than the requested amount. Direct subtraction can create a negative balance.

**Fix:** Implement the balance check in `Withdraw()` and return `ErrInsufficientFunds` when there is not enough money.

## 5. Account status is not checked

The code allows transfers from or to frozen accounts. This breaks the account business rules.

**Fix:** Check that the account is active in both `Withdraw()` and `Deposit()`.

## 6. The destination balance can overflow

The balance is stored as an `int64`. Adding an amount to a balance that is close to the maximum value can cause integer overflow and produce an invalid negative balance.

**Fix:** Check the maximum possible balance in `Deposit()` before adding the amount. Return `ErrBalanceOverflow` if the new balance is too large.

## 7. The usecase creates mutations directly

The usecase builds both `Mutation` objects itself. This makes the usecase responsible for database details such as table names and column names.

**Fix:** Call the repository's `UpdateMut()` method for each account and use the returned mutations.

## 8. Dirty fields are not tracked or checked

The code always creates two mutations with balance updates, even if the balances have not changed. For example, a zero amount produces unnecessary updates.

**Fix:** Mark the balance as dirty in the domain methods after a successful change. The repository should include only dirty fields in the mutation and return `nil` when there are no changes.

## 9. The usecase applies mutations directly

The usecase calls `uc.db.Apply()`. This breaks the architecture rule because applying updates is the responsibility of the service layer and the committer.

**Fix:** Collect the mutations into a plan and return it to the service layer.

## 10. The updates are applied separately

The first mutation can succeed while the second mutation fails. In this case, money can leave the source account without reaching the destination account.

**Fix:** The service layer should apply all mutations in the same database transaction. If any mutation fails, it must roll back the entire transaction.

## 11. The usecase returns only an error

The method returns `error`, so the service layer cannot receive a mutation plan.

**Fix:** Change the return type to `(*Plan, error)`. Return a plan on success and a nil plan with an error when the transfer fails.
