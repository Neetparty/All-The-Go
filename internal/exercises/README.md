# Go backend exercises

Thirty independent exercises: 6 Starter, 12 Mid, 7 Advanced, and 5 Senior.
They use in-memory fixtures, without changing the application's existing routes
or requiring PostgreSQL.

**Progress: 6 of 30 complete.** All six Starter exercises pass their 21 fixture
cases. The next exercise is [Order cursor pagination](mid/cursorpage).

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
go test -v ./internal/exercises/starter/carttotal -run 'TestExercise/multiple_skus'
go test -race ./internal/exercises/...
```

The fixture files are validated on every run. Behavior checks are skipped while
`Run` returns `ErrNotImplemented`; after implementation, they compare the
typed output to `want` and check failures marked `want_error`. Successful
outputs must match exactly, including the distinction between a null and an
empty slice. Some failure cases also check partial output or an error substring.

Prices are in integer satang. Time-based cases include fixed timestamps or
offsets for a fake clock. For HTTP exercises, status values describe the HTTP
contract; use `httptest` when you implement the transport, without registering
routes in the main API.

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
| 7 | [Order cursor pagination](mid/cursorpage) | 2 | Not started | — | — |
| 8 | [Request ID and access log](mid/requestlog) | 3 | Not started | — | — |
| 9 | [Upstream deadline and cancellation](mid/upstreamtimeout) | 2 | Not started | — | — |
| 10 | [Upstream GET retries](mid/readretry) | 4 | Not started | — | — |
| 11 | [Concurrent stock reservations](mid/stockreserve) | 2 | Not started | — | — |
| 12 | [TTL cache](mid/ttlcache) | 1 | Not started | — | — |
| 13 | [Per-client token bucket](mid/clientlimit) | 2 | Not started | — | — |
| 14 | [Document access control](mid/documentaccess) | 5 | Not started | — | — |
| 15 | [Domain errors at the HTTP boundary](mid/errorstatus) | 3 | Not started | — | — |
| 16 | [Bounded worker pool](mid/workerpool) | 1 | Not started | — | — |
| 17 | [Streaming upload checksum](mid/uploadchecksum) | 3 | Not started | — | — |
| 18 | [Partial settings update](mid/patchsettings) | 3 | Not started | — | — |

## Advanced

| # | Exercise | Cases | Status | Review score | Review notes |
| --- | --- | ---: | --- | ---: | --- |
| 19 | [Concurrent dashboard aggregation](advanced/dashboard) | 2 | Not started | — | — |
| 20 | [Cache stampede protection](advanced/stampede) | 1 | Not started | — | — |
| 21 | [Optimistic concurrency with ETags](advanced/noteversion) | 1 | Not started | — | — |
| 22 | [Webhook signature validation](advanced/webhooksig) | 4 | Not started | — | — |
| 23 | [Graceful HTTP shutdown](advanced/httpdrain) | 2 | Not started | — | — |
| 24 | [Order state machine](advanced/orderstates) | 6 | Not started | — | — |
| 25 | [Atomic configuration snapshots](advanced/configreload) | 2 | Not started | — | — |

## Senior

| # | Exercise | Cases | Status | Review score | Review notes |
| --- | --- | ---: | --- | ---: | --- |
| 26 | [Idempotent order creation](senior/idempotency) | 2 | Not started | — | — |
| 27 | [Atomic credit transfer](senior/credittransfer) | 2 | Not started | — | — |
| 28 | [Job retries and dead-letter queue](senior/jobretry) | 1 | Not started | — | — |
| 29 | [Circuit breaker with a single probe](senior/circuitbreak) | 1 | Not started | — | — |
| 30 | [SSE replay and live continuation](senior/ssereplay) | 2 | Not started | — | — |
