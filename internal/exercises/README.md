# Go backend exercises

Thirty independent exercises: 6 Starter, 12 Mid, 7 Advanced, and 5 Senior.
They use in-memory fixtures, without changing the application's existing routes
or requiring PostgreSQL.

**Progress: 7 of 30 complete.** The six Starter exercises and Order cursor
pagination pass all 30 fixture cases. The next exercise is
[Request ID and access log](mid/requestlog).
The remaining 23 exercises have 119 cases covering normal paths, boundary
conditions, and failures that can expose incorrect state or side effects.

Review scores are out of 10 and consider correctness, edge cases, and code
clarity. A dash means the exercise has not been reviewed yet.

Each exercise has the same layout:

- `repository.go`: fixture types and an instance that holds one case's mock data.
- `service.go`: input/output types and the `Service.Run` starter for your solution.
- `service_test.go`: a table-driven test that creates a repository and a service
  for each case.
- `testdata/cases.json`: initial data, inputs, and expected results or errors.

Start by reading the task comment in `service.go`. Implement `Service.Run`
and put any storage or dependency behavior in the repository. `Run` is the
test entry point: for an exercise with several calls, it can drive smaller
operations in sequence or concurrently as described by the fixture.

```sh
go test -v ./internal/exercises/starter/carttotal
go test -v ./internal/exercises/mid/cursorpage -run 'TestExercise/cursor_keeps_remaining_orders_at_the_same_timestamp'
go test -race -timeout 30s ./internal/exercises/...
```

The fixture files are validated on every run. Behavior checks are skipped while
`Run` returns `ErrNotImplemented`; after implementation, they compare the
typed output to `want` and check failures marked `want_error`. Successful
outputs must match exactly, including the distinction between a null and an
empty slice. Some failure cases also check partial output or an error substring.

Prices are in integer satang. Time-based cases include fixed timestamps or
offsets for a fake clock. For concurrency cases, start requests with a barrier
and derive counts and cleanup flags from the fake dependency or live state.
For HTTP exercises, status values describe the HTTP contract. Use `httptest`
to exercise the transport without registering routes in the main API.

## Starter

| # | Exercise | Cases | Status | Review score | Review notes |
| --- | --- | ---: | --- | ---: | --- |
| 1 | [Cart total](starter/carttotal) | 3 | Complete | 8.5/10 | Keep the running total as `int64` and return distinct errors for unknown SKUs and invalid quantities. |
| 2 | [Strict user JSON](starter/createuser) | 5 | Complete | 7.5/10 | Require `io.EOF` after decoding the first JSON object. Add a case with two consecutive objects. |
| 3 | [Product lookup](starter/productbyid) | 2 | Complete | 8.5/10 | Use `products[id]` with the map lookup boolean instead of scanning every product. |
| 4 | [Configuration defaults](starter/configdefaults) | 4 | Complete | 7.5/10 | Reject `timeout <= 0` and add a test for `REQUEST_TIMEOUT=-1s`. |
| 5 | [Shipping fee boundaries](starter/shippingfee) | 4 | Complete | 9.5/10 | Use a descriptive error for a negative subtotal, such as `subtotal must be non-negative`. |
| 6 | [Streaming log summary](starter/logsummary) | 3 | Complete | 8.5/10 | Match the level token exactly so `INFORMATION` is invalid. Check `scanner.Err()` so read failures do not look like success. |

## Mid

| # | Exercise | Cases | Status | Review score | Review notes |
| --- | --- | ---: | --- | ---: | --- |
| 7 | [Order cursor pagination](mid/cursorpage) | 9 | Complete | 9/10 | Use a binary search over the sorted orders to avoid rescanning earlier orders on every page. |
| 8 | [Request ID and access log](mid/requestlog) | 5 | Not started | — | — |
| 9 | [Upstream deadline and cancellation](mid/upstreamtimeout) | 4 | Not started | — | — |
| 10 | [Upstream GET retries](mid/readretry) | 8 | Not started | — | — |
| 11 | [Concurrent stock reservations](mid/stockreserve) | 5 | Not started | — | — |
| 12 | [TTL cache](mid/ttlcache) | 3 | Not started | — | — |
| 13 | [Per-client token bucket](mid/clientlimit) | 4 | Not started | — | — |
| 14 | [Document access control](mid/documentaccess) | 7 | Not started | — | — |
| 15 | [Domain errors at the HTTP boundary](mid/errorstatus) | 5 | Not started | — | — |
| 16 | [Bounded worker pool](mid/workerpool) | 3 | Not started | — | — |
| 17 | [Streaming upload checksum](mid/uploadchecksum) | 6 | Not started | — | — |
| 18 | [Partial settings update](mid/patchsettings) | 8 | Not started | — | — |

## Advanced

| # | Exercise | Cases | Status | Review score | Review notes |
| --- | --- | ---: | --- | ---: | --- |
| 19 | [Concurrent dashboard aggregation](advanced/dashboard) | 6 | Not started | — | — |
| 20 | [Cache stampede protection](advanced/stampede) | 3 | Not started | — | — |
| 21 | [Optimistic concurrency with ETags](advanced/noteversion) | 3 | Not started | — | — |
| 22 | [Webhook signature validation](advanced/webhooksig) | 8 | Not started | — | — |
| 23 | [Graceful HTTP shutdown](advanced/httpdrain) | 4 | Not started | — | — |
| 24 | [Order state machine](advanced/orderstates) | 12 | Not started | — | — |
| 25 | [Atomic configuration snapshots](advanced/configreload) | 4 | Not started | — | — |

## Senior

| # | Exercise | Cases | Status | Review score | Review notes |
| --- | --- | ---: | --- | ---: | --- |
| 26 | [Idempotent order creation](senior/idempotency) | 4 | Not started | — | — |
| 27 | [Atomic credit transfer](senior/credittransfer) | 5 | Not started | — | — |
| 28 | [Job retries and dead-letter queue](senior/jobretry) | 3 | Not started | — | — |
| 29 | [Circuit breaker with a single probe](senior/circuitbreak) | 3 | Not started | — | — |
| 30 | [SSE replay and live continuation](senior/ssereplay) | 6 | Not started | — | — |
