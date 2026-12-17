package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"go.krewire.com/tui/core"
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
	app.Command(tui.NewCommand(
		"info",
		"Print terminal capabilities",
		nil,
		func(_ *flag.FlagSet) tui.ExitCode {
			fmt.Fprintf(out, "%s color=%v\n", t.Paint("krewire-tui", term.ColorGreen, []term.Style{term.StyleBold}), t.ColorSupported)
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
