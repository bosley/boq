// Package trace writes optional verbose build and compile progress.
package trace

import (
	"fmt"
	"io"
)

// Logger writes verbose progress lines. A nil logger or a logger with no
// writer is silent.
type Logger struct {
	w io.Writer
}

// New returns a logger that writes to w. A nil writer disables output.
func New(w io.Writer) *Logger {
	return &Logger{w: w}
}

// Enabled reports whether verbose output is on.
func (l *Logger) Enabled() bool {
	return l != nil && l.w != nil
}

// Printf writes one verbose line. The logger adds the boqc prefix.
func (l *Logger) Printf(format string, args ...interface{}) {
	if !l.Enabled() {
		return
	}
	fmt.Fprintf(l.w, "boqc: "+format+"\n", args...)
}
