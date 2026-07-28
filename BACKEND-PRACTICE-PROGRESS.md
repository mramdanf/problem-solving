# Backend Interview Practice Progress

Last updated: July 28, 2026

## How to Continue

The learner prefers super-easy, one-question-at-a-time exercises. Review each answer briefly, correct only what is needed, then give the next question. Do not include hints unless explicitly requested.

## Week 1: Foundations

- [x] Arrays, strings, maps, and two-pointer techniques
  - Contains Duplicate: hash map, `O(n)` time and `O(n)` space.
  - Palindrome: two pointers, `O(n)` time and `O(1)` space.
- [x] Go slices, maps, pointers, interfaces, and error handling
  - A nil map can be read from but cannot be written to. Initialize it with `make(map[K]V)` or `map[K]V{}`.
  - Return a pointer to a real slice element with `&users[i]`, not `&user` from a range loop.
  - Interfaces are implemented implicitly when a type has the required methods.
  - Check returned errors immediately.
- [x] HTTP request lifecycle and REST API design
  - Lifecycle: client request, router, handler, response, client receives response.
  - `GET /users/:id`, `POST /users`, and `PATCH /users/:id`.
  - Key status codes: `200`, `201 Created`, `204 No Content`, `400`, `401`, `403`, and `404`.
  - Implemented a Go health endpoint exercise. Expected route: `GET /health`.
- [x] SQL joins, normalization, and basic indexing
  - `INNER JOIN` for matching records and `LEFT JOIN` to retain rows from the left table.
  - `COUNT(o.id)` gives zero for unmatched left-joined rows.
  - Use `COALESCE(SUM(o.total), 0)` to turn a null aggregate into zero.
  - Normalize repeated user fields into `users`, then reference with `orders.user_id`.
  - Use `EXPLAIN` to inspect query plans.
  - Composite index exercise: `orders(status, created_at DESC)` for filtering status then sorting by newest.

## Week 2: Backend Topics

### Completed

- [x] Authentication versus authorization
  - Authentication establishes who the user is.
  - Authorization decides what an authenticated user can do.
  - Missing credentials: `401 Unauthorized`.
  - Authenticated user without permission: `403 Forbidden`.
- [x] API validation, pagination, and status codes
  - Invalid input: `400 Bad Request` with useful field-level errors.
  - Example pagination: `GET /users?page=2&pageSize=20`.
  - Useful response metadata: `currentPage`, `pageSize`, `totalSize`, `totalPages`, `next`, and `previous`.
- [x] Unit tests, mocks, and dependency injection basics
  - Wrote a passing table-driven Go test in `go-refresher/addition/add_test.go`.
  - Inject dependencies through an interface, such as `NewUserService(repo UserRepository)`.
  - A successful repository mock returns a fake user and `nil` error.
- [x] Database indexes and query execution basics
  - `EXPLAIN SELECT ...` shows the execution plan.
  - Index filter columns, and use composite indexes when filtering then sorting.

### Next Question

Continue from this question:

> A query filters by `status` and sorts by `created_at DESC`. Why is the index `(status, created_at DESC)` generally more useful than two separate indexes on `status` and `created_at`?

Expected learning point: a composite index can support the filter and the ordering together, avoiding extra work such as sorting the matching rows.

## Practice Style and Feedback Notes

- Keep questions small and focused.
- Ask for an explanation after an answer when it reinforces a key distinction.
- The learner learns well through code review and short corrections.
- When reviewing Go exercises, remind them to remove copied question comments from submitted files.
