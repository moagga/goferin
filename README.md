# Goferin

A collection of independent projects for building Go proficiency through hands-on
implementation. The focus is idiomatic Go, concurrency, performance, and distributed
systems.

The learner writes the code. Agents primarily help discuss ideas, explain Go
concepts, explore trade-offs, and review work. Code generation or source changes
require an explicit request for the task.

## Project index

| Project | Current state | Learning objectives |
| --- | --- | --- |
| [Cachet](cachet/) | In progress: LRU cache implementation, tests, and application scaffolding are present. | Cache data structures, pointers and value semantics, interfaces, error handling, and testing. The roadmap also targets generics and TTL behavior. |
| [Throttlepipe](throttlepipe/) | Planned: empty directory; no Go module yet. | Intended focus: concurrent pipelines, bounded concurrency, backpressure, cancellation, and graceful shutdown. |

These objectives describe learning targets, not completed features. See the
[Go proficiency plan](golang-proficiency-plan.md) for the detailed phases, topics,
resources, and progress checklist.

## Learning objectives

- **Idiomatic Go:** use interfaces, generics, error handling, contexts, and package
  boundaries deliberately; understand pointer and value semantics.
- **Concurrency:** reason about goroutines, channels, synchronization, races,
  cancellation, and resource lifetimes.
- **Performance:** use benchmarks and profiles to understand allocations, garbage
  collection, contention, and the runtime before optimizing.
- **Networking and distributed systems:** build understanding of HTTP, gRPC,
  streaming, resilience, messaging, observability, and replication through Go.
- **Maintainable design:** choose package boundaries and dependency wiring that fit
  each project, and practice unit, integration, fuzz, and race testing as appropriate.
- **Engineering judgment:** explain design trade-offs, review Go source, and record
  what experiments and measurements establish.

## Repository structure

The parent directory is a logical container. Each initialized project owns its
`go.mod`, dependencies, Go version requirements, source, and tests. There is no
parent Go module or shared Go workspace.

```text
goferin/
├── AGENTS.md
├── README.md
├── .gitignore
├── golang-proficiency-plan.md
├── cachet/
│   ├── AGENTS.md
│   ├── go.mod
│   ├── go.sum
│   └── ...
└── throttlepipe/                 # Planned project
```

Keep projects independently buildable and testable. Introduce a shared workspace
or cross-project dependency only when a learning exercise calls for it.

## Working on a project

1. Open the individual project directory in IntelliJ IDEA with the Go plugin,
   using a separate IDE project for each Go module.
2. Select a Go SDK compatible with that project's `go.mod`.
3. Read the parent [AGENTS.md](AGENTS.md) and the project's own guidance, if present.
4. Run build and validation commands from that project's directory. A parent-level
   `go test ./...` is not an aggregate test command for these independent modules.
5. Record learning notes and update the project index as projects evolve.

For Cachet, [its AGENTS.md](cachet/AGENTS.md) documents the available Make targets
and project conventions. Its `make test` target runs tests with the race detector.

The parent `.gitignore` covers generated Go artifacts, local workspace files,
IntelliJ metadata, and local environment files throughout the directory tree.
Keep each project's `go.mod` and any generated `go.sum` in version control.
