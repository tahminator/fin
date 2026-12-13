# Route and database method metrics

Prometheus shows which API routes and which repository methods run, how often, and how long each one takes.

## Changes to earlier plans

- [init.md](init.md) §1 Metric labels and §5.8 Observability: two labels are derived from code rather than from `iota` enums. `route` is the matched `ServeMux` pattern and `method` is the repository method that issued a query. Both are bounded by the routes and methods compiled into the binary, so cardinality stays fixed per build. They are not pre-initialized, because their values are only known once a route or method runs.
- [init.md](init.md) §5.8 Observability: `Recorder` gains `RouteServed` and `QueryExecuted`. `serve.go` builds the pool with `pgxpool.ParseConfig` so it can attach `metrics.NewQueryTracer(recorder)`.

## Routes

`server.Observe` reads `r.Pattern` after the app mux has matched the request, so huma operations, OAuth, MCP, auth and the SPA all report their registered pattern, such as `GET /api/accounts/{accountId}`. Requests that match no pattern use `unmatched`. Ops routes stay outside observation. Request logs gain a `route` field.

| Metric                            | Type      | Labels                  |
| --------------------------------- | --------- | ----------------------- |
| `fin_http_route_requests_total`   | counter   | `route`, `status_class` |
| `fin_http_route_duration_seconds` | histogram | `route`                 |

## Database methods

`metrics.QueryTracer` implements pgx's `QueryTracer` and `BatchTracer`. On each query or batch start it walks the call stack to the first method in `internal/repository/postgres`, such as `AccountRepository.ListByUser`, skipping package helpers like `count` and closures. Queries issued from anywhere else use `other`. A query ends when pgx finishes it, which for `Query` includes reading its rows. `pgx.ErrNoRows` counts as success. A batch is one observation.

Each query is one observation, so a method that runs a page query and a count query records two.

| Metric                          | Type      | Labels              |
| ------------------------------- | --------- | ------------------- |
| `fin_db_queries_total`          | counter   | `method`, `outcome` |
| `fin_db_query_duration_seconds` | histogram | `method`            |
