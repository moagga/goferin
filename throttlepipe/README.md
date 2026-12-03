# Throttlepipe

An independent Go learning project for building a concurrent, backpressure-aware
data pipeline with bounded concurrency, cancellation, and graceful shutdown.

## Current state

This is a minimal scaffold. The application entry point is empty and exits
successfully without output. The pipeline package is a placeholder; processing
behavior, concurrency, cancellation, and tests remain learning exercises.

## Requirements

- Go 1.26 or a compatible newer toolchain.
- Make for the convenience targets below.
- A working C toolchain for Go's race detector (`make test`).

There are no external dependencies. This project owns its `go.mod` and does not
depend on sibling projects or a shared Go workspace.

## Layout

```text
throttlepipe/
├── AGENTS.md
├── README.md
├── Makefile
├── go.mod
├── cmd/throttlepipe/main.go
└── internal/pipeline/doc.go
```

`cmd/throttlepipe` is the executable entry point. `internal/pipeline` is reserved
for pipeline behavior; Go's `internal` directory rule prevents unrelated projects
from importing it. Add further packages when the implementation needs them.

## Development

Run these commands from the `throttlepipe` directory:

| Command | Purpose |
| --- | --- |
| `make fmt` | Format source with `gofmt`. |
| `make build` | Build the executable at `bin/throttlepipe`. |
| `make run` | Run the application. |
| `make test` | Run tests with the race detector and a 60-second timeout. |
| `make vet` | Run Go's static checks. |
| `make check` | Run tests and vet. |
| `make` | Run checks and build. |

The build output is ignored by the parent repository's `.gitignore`. Until tests
are added, `make test` reports `[no test files]` for each package.

## Learning focus

- Goroutines, channels, and fan-in/fan-out.
- Bounded workers and backpressure.
- Context cancellation, channel ownership, and graceful shutdown.
- Race detection and goroutine lifetime management.

These are intended objectives, not implemented features. The learner chooses the
pipeline's data format and stages as implementation progresses. See the parent
[Go proficiency plan](../golang-proficiency-plan.md) for the broader roadmap.
