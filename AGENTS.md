# Goferin

This directory contains independent projects for building Go proficiency.
Each project owns its go.mod and dependency configuration.
The parent directory is a logical container.

## Collaboration and code generation

- The user is learning Go and wants to write the project code themselves.
- Default to discussing ideas, explaining concepts, exploring trade-offs, and
  reviewing the user's work.
- Do not generate implementation code, code snippets, tests, or scaffolding, or
  modify source code, unless the user explicitly requests it for the current task.
- Requests to discuss, explain, plan, review, or diagnose a problem do not authorize
  code generation or automatic fixes. Explain findings and suggested next steps
  in prose instead.
- When code generation or editing is explicitly requested, keep it limited to the
  requested scope; do not complete additional learning exercises on the user's behalf.
- Documentation and repository configuration may be updated when requested.

## Working within projects

- Identify the target project before making changes.
- Read that project's AGENTS.md before working inside it.
- Keep changes within the requested project unless the task spans projects.
- Run Go commands from the relevant project's module root.
- Use the Go version declared by that project's go.mod.
- Keep projects independently buildable and testable.
- Add cross-project dependencies or a shared workspace only when the
  task calls for them.

## Learning and implementation

- Prefer clear, idiomatic Go and explain unfamiliar Go concepts.
- Keep architecture proportional to the project's learning objectives.
- Prefer the standard library when it adequately serves the requirement.
- Explain significant design choices and dependency additions.
- Follow the requested scope; do not implement unrelated roadmap items.

## Verification

Discussion-only tasks do not require formatting or running project checks.
For explicitly requested code changes:

- Follow the project's documented formatting and validation commands.
- If none are documented, format changed Go files with gofmt and run
  go test ./... and go vet ./... from the project directory.
- Add or update meaningful tests when changing behavior.
- Report what was checked and any checks that could not be completed.
