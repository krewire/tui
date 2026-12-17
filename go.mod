module github.com/krewire/tui

go 1.27.3

require (
	go.krewire.com/tui/core v0.0.0
	go.krewire.com/tui/term v0.0.0
)

replace (
	go.krewire.com/core/errors => ../go/core/errors
	go.krewire.com/tui/core => ../go/tui/core
	go.krewire.com/tui/term => ../go/tui/term
)
