package safego

import (
	"log/slog"
	"runtime/debug"
)

// Go runs fn in a background goroutine with panic recovery so an unexpected
// panic in an async task cannot crash the entire server process.
func Go(name string, fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				slog.Error(
					"background_goroutine_panic",
					"name", name,
					"recover", r,
					"stack", string(debug.Stack()),
				)
			}
		}()
		fn()
	}()
}
