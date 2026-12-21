# Assignment 1. Library loans in Go

Open this folder in a terminal with Go 1.26 or later. Read the assignment brief before editing.

1. Implement the missing parts of catalog/catalog.go and main.go.
2. Run `go test -v ./...`. The five supplied checks fail until you implement the missing behavior. They cover only part of the brief.
3. Run `go run .` and compare all 16 lines with expected.txt. The program must calculate the results. Do not read the expected output as input.
4. Run `go fmt ./...` and repeat the checks. Keep the supplied tests in your submission.

## Student notes

- **Full name:** Nikita Bychkov
- **Group:** SE-2517
- **Repository link:** https://github.com/LioNane/ap1-assignment1.git
- **To run the program:** Run `go run .` from the module root (and `go test -v ./...` to run the tests).
- **Why the slice and the map serve different purposes:** The slice (`[]Book`) preserves the arrival order of books and makes it easy to iterate over them in insertion order. The map (`map[int]int`) maps each book ID to its index in the slice, providing fast $O(1)$ lookups by ID without scanning the entire slice.
- **How you distinguish a missing ID from position zero:** Using Go's comma-ok idiom (`idx, ok := c.index[id]`). If `ok` is `true`, the key exists even when `idx` is `0` (the first element in the slice). If `ok` is `false`, the ID is missing from the catalog.
- **Which two calls you defer, when their arguments are evaluated and why the summary reflects the final state:** I defer `fmt.Println("CLOSED")` first and `printSummary(&c)` second. Because deferred calls execute in LIFO (last-in, first-out) order, `printSummary` runs before `CLOSED`. Arguments of deferred calls are evaluated immediately when the `defer` statement is registered; however, since `printSummary` receives a pointer (`&c`) rather than a copy, it reads the final state of the catalog when `main` returns.
- **Two additional checks with inputs, expected results and observed results:**
  1. *Second return of an already available book:*
     - **Starting state:** Catalog contains `{ID: 42, Title: "Dune", LoanDays: 0}`.
     - **Request:** `c.Return(42)`
     - **Expected result:** `"AVAILABLE"`
     - **Observed result & final state:** Returned `"AVAILABLE"`; book `42` remained unchanged (`LoanDays: 0`).
  2. *Invalid loan period on a book that is already on loan:*
     - **Starting state:** Catalog contains `{ID: 7, Title: "Solaris", LoanDays: 30}`.
     - **Request:** `c.Borrow(7, 35)`
     - **Expected result:** `"INVALID_DAYS"` (period validation runs before checking if the book is already on loan).
     - **Observed result & final state:** Returned `"INVALID_DAYS"`; book `7` remained unchanged (`LoanDays: 30`).
- **Sources:** Course lectures, A Tour of Go, Assignment 1 starter project, and an AI assistant (used for clarifying Go concepts)