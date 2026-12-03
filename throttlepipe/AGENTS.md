# Throttlepipe

Follow the parent `../AGENTS.md`. This project is an independent Go module for
learning concurrent pipelines, bounded concurrency, backpressure, cancellation,
and graceful shutdown.

## Learning boundaries

- The learner writes the implementation. Default to discussion, explanation, and
  review; generate or change code only when explicitly requested for the task.
- Keep scaffolding minimal. Add package boundaries and dependencies only when
  the current exercise needs them, preferring the standard library.
- The initial scaffold has no pipeline behavior or tests. Do not implement
  learning exercises as part of routine setup or review.

## Structure

- `cmd/throttlepipe`: application entry point.
- `internal/pipeline`: placeholder for the future pipeline implementation.
- `go.mod`: this project's Go version and dependencies.

## Validation

Run commands from this directory with a Go SDK compatible with `go.mod`:

- `make fmt`: format Go source with `gofmt`.
- `make build`: build `bin/throttlepipe`.
- `make test`: run tests with the race detector.
- `make vet`: run `go vet`.
- `make check`: run tests and vet.

For requested code changes, format changed files and run build, tests, and vet.
Add meaningful tests when behavior is introduced or changed. Discussion-only
tasks do not require checks.
