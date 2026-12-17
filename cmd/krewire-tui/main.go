package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"go.krewire.com/tui/core"
	"go.krewire.com/tui/core/prompt"
	"go.krewire.com/tui/term"
)

func buildApp(out io.Writer) *tui.App {
	app := tui.NewApp("krewire-tui", "0.1.0")
	t := term.NewTerminalFor(os.Stdout)
	if f, ok := out.(*os.File); ok {
		t = term.NewTerminalFor(f)
	} else {
		t = term.NewTerminalFor(nil)
	}
	p := &prompt.IO{Out: out, Term: t}
	app.Command(tui.NewCommand(
		"info",
		"Print terminal capabilities",
		nil,
		func(_ *flag.FlagSet) tui.ExitCode {
			fmt.Fprintf(out, "%s color=%v\n", t.Paint("krewire-tui", term.ColorGreen, []term.Style{term.StyleBold}), t.ColorSupported)
			return tui.ExitCodeSuccess
		},
	))
	app.Command(tui.NewCommand(
		"demo",
		"Render interactive prompt components",
		nil,
		func(_ *flag.FlagSet) tui.ExitCode {
			p.Intro("Krewire TUI")
			p.Note("Zero-dependency polyglot TUI components.", "Prompt Suite")
			p.Table([]string{"Component", "Runtime"}, [][]string{
				{"go.krewire.com/tui/core/prompt", "Go"},
				{"@krewire/tui", "TypeScript"},
			})
			p.Progress("Ready", 10, 10, 20)
			p.Outro("All components active.")
			return tui.ExitCodeSuccess
		},
	))
	return app
}

func main() {
	code := buildApp(os.Stdout).Run(os.Args[1:])
	if code != tui.ExitCodeSuccess {
		os.Exit(int(code))
	}
}
