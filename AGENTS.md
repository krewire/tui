# AGENTS.md — Krewire TUI

Operational guide for autonomous AI agents working inside the `krewire/tui` repository.

## Architecture & Invariants

- Multi-module monorepo comprising `core/` and `term/`.
- No `go.mod` at repository root; local coordination via `go.work` (also links `../krewire/errs`).
- Strictly pure-Go standard library only (`CGO_ENABLED=0`); `term` is a leaf package and must never import `core`.

## Language Standards

- Write all stored artifacts (code, comments, docstrings, docs, and commit messages) strictly in English.
- If the human writes in Indonesian or another language, reply in their language in chat while keeping stored artifacts in English.

## Quality Gates

Before finishing work:
```bash
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build ./...
```
