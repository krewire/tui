package tui

// Regression cases salvaged from the closed PR #5 branch
// (fix/tui-terminal-output-sanitization, commits 882034f and 2d264e3) that
// are not covered by help_test.go. Ported to the current core module layout;
// see krewire/tui#7 for the disposition record.

import (
	"bytes"
	"flag"
	"strings"
	"testing"
	"unicode"

	"github.com/krewire/krewire/errs"
	"github.com/krewire/tui/term"
)

var forbiddenTerminalContent = []string{"\x1b", "\x07", "\r", "\u009b", "evil.example", "Ym9keQ=="}

func assertNoTerminalControl(t *testing.T, label, out string) {
	t.Helper()
	for _, forbidden := range forbiddenTerminalContent {
		if strings.Contains(out, forbidden) {
			t.Errorf("%s contains forbidden terminal content %q: %q", label, forbidden, out)
		}
	}
	for _, r := range out {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			t.Errorf("%s retained control rune U+%04X", label, r)
		}
	}
}

func TestHelpOutput_SanitizesDescriptionExampleAndC1Controls(t *testing.T) {
	malicious := "\x1b[2Jvisible " +
		"\x1b]8;;https://evil.example\x07linked\x1b]8;;\x07 " +
		"\x1b]52;c;Ym9keQ==\x07 clipboard " +
		"\x07 BEL \r CR \u009b31m C1"

	var stderr bytes.Buffer
	app := NewApp("demo"+malicious, "1.0.0").WithDescription("description " + malicious)
	cmd := NewCommand("inspect", "about "+malicious, func(fs *flag.FlagSet) {
		fs.String("label", "", "flag usage "+malicious)
	}, successHandler).WithExample("demo inspect " + malicious)
	app.Command(cmd)
	app.stderr = &stderr
	app.terminal = &term.Terminal{ColorSupported: false}

	if got := app.Run([]string{"help", "inspect"}); got != errs.ExitCodeSuccess {
		t.Fatalf("Run(help inspect) = %v, want success", got)
	}
	out := stderr.String()
	assertNoTerminalControl(t, "command help", out)
	for _, want := range []string{"demo", "visible", "linked", "clipboard", "flag usage", "C1"} {
		if !strings.Contains(out, want) {
			t.Errorf("command help missing safe text %q: %s", want, out)
		}
	}

	stderr.Reset()
	if got := app.Run([]string{"help"}); got != errs.ExitCodeSuccess {
		t.Fatalf("Run(help) = %v, want success", got)
	}
	general := stderr.String()
	assertNoTerminalControl(t, "general help", general)
	if !strings.Contains(general, "description visible") {
		t.Errorf("general help lost safe project metadata: %q", general)
	}
}

func TestRun_FlagParseDiagnosticsAreSanitized(t *testing.T) {
	var stderr bytes.Buffer
	app := NewApp("demo", "1.0.0").Command(NewCommand("ping", "ping", func(fs *flag.FlagSet) {
		fs.Bool("enabled", false, "enable feature")
	}, successHandler))
	app.stderr = &stderr
	app.terminal = &term.Terminal{ColorSupported: false}

	// The standard flag package echoes an undefined flag name verbatim
	// ("flag provided but not defined: -%s"), so attacker-influenced argv
	// (for example from a wrapper script or CI log replay) must not reach the
	// terminal as raw control sequences.
	if got := app.Run([]string{"ping", "--bad\x1b[2Jname\x1b]52;c;Ym9keQ==\x07\r\u009b31m"}); got != errs.ExitCodeUsage {
		t.Fatalf("Run() = %v, want usage error", got)
	}
	out := stderr.String()
	assertNoTerminalControl(t, "parse diagnostic", out)
	if !strings.Contains(out, "badname") {
		t.Errorf("parse diagnostic lost safe text: %q", out)
	}
}
