# Krewire TUI (`krewire/tui`)

> **Polyglot TUI runtime & CLI showcase consuming Krewire's modular Go (`krewire/go`) and TypeScript (`krewire/ts`) libraries.**

- **Go Consumer** ([showcase/](https://github.com/krewire/tui/tree/main/showcase)): Imports `go.krewire.com/tui/core` and `go.krewire.com/tui/term` from [krewire/go](https://github.com/krewire/go). CLI execution is unified under `krew tui` in [krewire/krew](https://github.com/krewire/krew).
- **TypeScript Consumer** ([ts/](https://github.com/krewire/tui/tree/main/ts)): Imports `@krewire/tui` and `@krewire/tui-term` from [krewire/ts](https://github.com/krewire/ts).

## Quality Gates

### Go
```bash
gofmt -l .
go vet ./...
go test ./...
CGO_ENABLED=0 go build ./...
```

### TypeScript
```bash
cd ts && npm install && npm run build && npm test
```
