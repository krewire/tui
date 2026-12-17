module github.com/krewire/tui/core

go 1.27.3

require (
	go.krewire.com/core/errors v0.0.0
	github.com/krewire/tui/term v0.0.0
)

replace (
	go.krewire.com/core/errors => ../../go/core/errors
	github.com/krewire/tui/term => ../term
)
