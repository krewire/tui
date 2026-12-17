package main

import (
	"bytes"
	"strings"
	"testing"

	"go.krewire.com/tui/core"
)

func TestAppInfoCommand(t *testing.T) {
	var out bytes.Buffer
	code := buildApp(&out).Run([]string{"info"})
	if code != tui.ExitCodeSuccess {
		t.Fatalf("Run(info) = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "krewire-tui") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestAppDemoCommand(t *testing.T) {
	var out bytes.Buffer
	code := buildApp(&out).Run([]string{"demo"})
	if code != tui.ExitCodeSuccess {
		t.Fatalf("Run(demo) = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "Prompt Suite") || !strings.Contains(out.String(), "100%") {
		t.Fatalf("unexpected demo output: %q", out.String())
	}
}
