# Go backend exercises

Thirty independent exercises: 6 Starter, 12 Mid, 7 Advanced, and 5 Senior.
They use in-memory fixtures, without changing the application's existing routes
or requiring PostgreSQL.

**Progress: 1 of 30 complete.** [Cart total](starter/carttotal) calculates the
total in satang and rejects unknown SKUs and quantities below one. All three
fixtures pass. The other exercises still return `ErrNotImplemented`.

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

| # | Exercise | Cases |
| --- | --- | ---: |
| 1 | [Cart total](starter/carttotal) | 3 |
| 2 | [Strict user JSON](starter/createuser) | 5 |
| 3 | [Product lookup](starter/productbyid) | 2 |
| 4 | [Configuration defaults](starter/configdefaults) | 4 |
| 5 | [Shipping fee boundaries](starter/shippingfee) | 4 |
| 6 | [Streaming log summary](starter/logsummary) | 2 |

## Mid

| # | Exercise | Cases |
| --- | --- | ---: |
| 7 | [Order cursor pagination](mid/cursorpage) | 2 |
| 8 | [Request ID and access log](mid/requestlog) | 3 |
| 9 | [Upstream deadline and cancellation](mid/upstreamtimeout) | 2 |
| 10 | [Upstream GET retries](mid/readretry) | 4 |
| 11 | [Concurrent stock reservations](mid/stockreserve) | 2 |
| 12 | [TTL cache](mid/ttlcache) | 1 |
| 13 | [Per-client token bucket](mid/clientlimit) | 2 |
| 14 | [Document access control](mid/documentaccess) | 5 |
| 15 | [Domain errors at the HTTP boundary](mid/errorstatus) | 3 |
| 16 | [Bounded worker pool](mid/workerpool) | 1 |
| 17 | [Streaming upload checksum](mid/uploadchecksum) | 3 |
| 18 | [Partial settings update](mid/patchsettings) | 3 |

## Advanced

| # | Exercise | Cases |
| --- | --- | ---: |
| 19 | [Concurrent dashboard aggregation](advanced/dashboard) | 2 |
| 20 | [Cache stampede protection](advanced/stampede) | 1 |
| 21 | [Optimistic concurrency with ETags](advanced/noteversion) | 1 |
| 22 | [Webhook signature validation](advanced/webhooksig) | 4 |
| 23 | [Graceful HTTP shutdown](advanced/httpdrain) | 2 |
| 24 | [Order state machine](advanced/orderstates) | 6 |
| 25 | [Atomic configuration snapshots](advanced/configreload) | 2 |

## Senior

| # | Exercise | Cases |
| --- | --- | ---: |
| 26 | [Idempotent order creation](senior/idempotency) | 2 |
| 27 | [Atomic credit transfer](senior/credittransfer) | 2 |
| 28 | [Job retries and dead-letter queue](senior/jobretry) | 1 |
| 29 | [Circuit breaker with a single probe](senior/circuitbreak) | 1 |
| 30 | [SSE replay and live continuation](senior/ssereplay) | 2 |
