# AGENTS.md — Krewire TUI

Agent guide for AI agents working inside `github.com/krewire/tui` ([https://github.com/krewire/tui](https://github.com/krewire/tui)).

`krewire/tui` is a polyglot TUI repository that consumes:
- Go libraries (`go.krewire.com/tui/core`, `go.krewire.com/tui/term`) from [krewire/go](https://github.com/krewire/go).
- TypeScript libraries (`@krewire/tui`, `@krewire/tui-term`) from [krewire/ts](https://github.com/krewire/ts).

## Rules
- Write all code, documentation, and commit messages strictly in English.
- Never use local filesystem paths in documentation; use GitHub URLs (`https://github.com/krewire/...`) or `go.krewire.com/...`.
- Verify both Go (`gofmt -l .`, `go vet ./...`, `go test ./...`, `CGO_ENABLED=0 go build ./...`) and TypeScript (`cd ts && npm run build && npm test`) gates before committing.
