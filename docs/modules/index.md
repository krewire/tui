# TUI Module Catalog

`tui` is the polyglot TUI runtime & showcase consuming `go.krewire.com/tui/*` and `@krewire/tui*`:

| Module | Import Path | Package Name | Focus |
|---|---|---|---|
| [`core`](./core.md) | `go.krewire.com/tui/core` | `tui` | CLI application builder (`App`), command dispatcher (`Command`), progressive-disclosure help, `<APP>_` environment config (`Env`), deterministic JSON output (`RenderJSON`, `Result`), and Levenshtein typo suggestions (`Suggest`). |
| [`term`](./term.md) | `go.krewire.com/tui/term` | `term` | Zero-dependency leaf package providing ANSI 16-color/style painting (`Paint`, `RawPaint`), terminal injection sanitization (`Sanitize`), TTY/environment capability detection (`NewTerminal`, `IsTerminal`), and stdout/stderr stream separation. |

## Dependency Boundary

```text
go.krewire.com/tui/core  (package tui)
   ├── imports go.krewire.com/tui/term
   └── imports go.krewire.com/core/errors
          │
          ▼
go.krewire.com/tui/term  (package term — Leaf)
   └── imports Go standard library only
```
