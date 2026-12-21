package diag

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	ansiReset = "\x1b[0m"
	ansiBold  = "\x1b[1m"
	ansiRed   = "\x1b[31m"
	ansiBlue  = "\x1b[34m"
)

// ColorEnabled reports whether ANSI color should be used for f.
func ColorEnabled(f *os.File) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if f == nil {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// Render writes diagnostics in rustc layout. sources maps span file names to
// the source text used for snippets. abort appends the rustc abort line.
func Render(w io.Writer, diags []Diagnostic, sources map[string]string, color bool, abort bool) {
	if len(diags) == 0 {
		return
	}

	ordered := append([]Diagnostic(nil), diags...)
	sort.SliceStable(ordered, func(i, j int) bool {
		a, b := ordered[i], ordered[j]
		if a.Span.File != b.Span.File {
			return a.Span.File < b.Span.File
		}
		if a.Span.Line != b.Span.Line {
			return a.Span.Line < b.Span.Line
		}
		return a.Span.Column < b.Span.Column
	})

	for i, d := range ordered {
		if i > 0 {
			fmt.Fprintln(w)
		}
		renderOne(w, d, sources, color)
	}

	if abort {
		fmt.Fprintln(w)
		fmt.Fprintln(w, paint(color, ansiBold+ansiRed, abortLine(len(ordered))))
	}
}

func renderOne(w io.Writer, d Diagnostic, sources map[string]string, color bool) {
	header := fmt.Sprintf("%s[%s]: %s", "error", d.Code, d.Message)
	if d.Code == "" {
		header = "error: " + d.Message
	}
	fmt.Fprintln(w, paintErrorHeader(color, header, string(d.Code)))

	if !d.hasSpan() {
		for _, note := range d.Notes {
			fmt.Fprintf(w, "   %s %s\n", paint(color, ansiBold+ansiBlue, "="), note)
		}
		return
	}

	fmt.Fprintf(w, "  %s %s:%d:%d\n",
		paint(color, ansiBold+ansiBlue, "-->"),
		d.Span.File,
		d.Span.Line,
		d.Span.Column,
	)

	src := ""
	if sources != nil {
		src = sources[d.Span.File]
	}
	lineText, ok := sourceLine(src, d.Span.Line)
	gutter := gutterWidth(d.Span.Line)
	pad := strings.Repeat(" ", gutter)

	fmt.Fprintf(w, "%s %s\n", pad, paint(color, ansiBold+ansiBlue, "|"))
	if ok {
		if prev, prevOK := sourceLine(src, d.Span.Line-1); prevOK {
			fmt.Fprintf(w, "%s %s %s\n",
				paint(color, ansiBold+ansiBlue, fmt.Sprintf("%*d", gutter, d.Span.Line-1)),
				paint(color, ansiBold+ansiBlue, "|"),
				prev,
			)
		}
		fmt.Fprintf(w, "%s %s %s\n",
			paint(color, ansiBold+ansiBlue, fmt.Sprintf("%*d", gutter, d.Span.Line)),
			paint(color, ansiBold+ansiBlue, "|"),
			lineText,
		)
		carets, label := caretLine(lineText, d.Span.Column, d.Span.Length, d.Label)
		fmt.Fprintf(w, "%s %s %s\n", pad, paint(color, ansiBold+ansiBlue, "|"), paint(color, ansiBold+ansiRed, carets+label))
	}

	for _, note := range d.Notes {
		fmt.Fprintf(w, "%s %s %s\n", pad, paint(color, ansiBold+ansiBlue, "="), note)
	}
}

func paintErrorHeader(color bool, header, code string) string {
	if !color {
		return header
	}
	if code == "" {
		return ansiBold + ansiRed + "error" + ansiReset + ansiBold + strings.TrimPrefix(header, "error") + ansiReset
	}
	prefix := "error[" + code + "]"
	rest := strings.TrimPrefix(header, prefix)
	return ansiBold + ansiRed + "error" + ansiReset + ansiBold + "[" + code + "]" + ansiReset + ansiBold + rest + ansiReset
}

func paint(color bool, codes, text string) string {
	if !color || text == "" {
		return text
	}
	return codes + text + ansiReset
}

func gutterWidth(line int) int {
	width := len(fmt.Sprintf("%d", line))
	if width < 2 {
		return 2
	}
	return width
}

func sourceLine(src string, line int) (string, bool) {
	if src == "" || line <= 0 {
		return "", false
	}
	lines := strings.Split(src, "\n")
	if line > len(lines) {
		return "", false
	}
	text := lines[line-1]
	return strings.TrimSuffix(text, "\r"), true
}

func caretLine(lineText string, column, length int, label string) (string, string) {
	if column < 1 {
		column = 1
	}
	if length < 1 {
		length = 1
	}

	runes := []rune(lineText)
	start := column - 1
	if start > len(runes) {
		start = len(runes)
	}

	var b strings.Builder
	for i := 0; i < start; i++ {
		if runes[i] == '\t' {
			b.WriteByte('\t')
		} else {
			b.WriteByte(' ')
		}
	}

	remain := len(runes) - start
	if remain < 1 {
		remain = 1
	}
	if length > remain {
		length = remain
	}
	b.WriteString(strings.Repeat("^", length))

	suffix := ""
	if label != "" {
		suffix = " " + label
	}
	return b.String(), suffix
}

// VisibleWidth returns the rune width of s, ignoring ANSI sequences.
func VisibleWidth(s string) int {
	n := 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			for i < len(s) && s[i] != 'm' {
				i++
			}
			if i < len(s) {
				i++
			}
			continue
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		i += size
		n++
	}
	return n
}
