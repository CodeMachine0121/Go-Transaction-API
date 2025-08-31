# Integration tests

This folder contains integration tests for the HTTP API. Tests here run against a real Gin router started in-process.

How to run:

- Run all integration tests: `go test -v -tags=integration ./test/integration/...`
- Run with race detector: `go test -race -v -tags=integration ./test/integration/...`

Notes:

- Tests are guarded by the `integration` build tag so they won't run with the default `go test`.
- The helper `suite_test.go` starts the HTTP server using `internal/httpserver.SetupRouter()`.
