// Package logs implements Job log capture: the line model, secret masking hook,
// in-memory ring, zstd NDJSON segments in the blob store and live subscribers
// (M13 §8).
package logs

import (
	"strings"
	"unicode/utf8"
)

// MaxLine is the longest stored line; longer ones are split.
const MaxLine = 16 << 10

// Splitter turns a byte stream into lines: it splits on \n, collapses carriage
// returns (only the text after the last \r survives, so progress bars do not
// flood) and splits lines longer than MaxLine. ANSI sequences pass untouched.
type Splitter struct {
	buf  []byte
	Emit func(text string)
}

// Write feeds bytes; complete lines are emitted.
func (s *Splitter) Write(p []byte) (int, error) {
	s.buf = append(s.buf, p...)
	for {
		i := indexByte(s.buf, '\n')
		if i < 0 {
			break
		}
		s.line(string(s.buf[:i]))
		s.buf = s.buf[i+1:]
	}
	for len(s.buf) > MaxLine {
		cut := cutPoint(s.buf)
		s.line(string(s.buf[:cut]))
		s.buf = s.buf[cut:]
	}
	return len(p), nil
}

// Flush emits any trailing partial line.
func (s *Splitter) Flush() {
	if len(s.buf) > 0 {
		s.line(string(s.buf))
		s.buf = nil
	}
}

func indexByte(b []byte, c byte) int {
	for i, x := range b {
		if x == c {
			return i
		}
	}
	return -1
}

func cutPoint(b []byte) int {
	cut := MaxLine
	for cut > 0 && !utf8.RuneStart(b[cut]) {
		cut--
	}
	if cut == 0 {
		cut = MaxLine
	}
	return cut
}

func (s *Splitter) line(l string) {
	l = strings.TrimSuffix(l, "\r")
	if i := strings.LastIndexByte(l, '\r'); i >= 0 {
		l = l[i+1:]
	}
	l = strings.ToValidUTF8(l, "�")
	for len(l) > MaxLine {
		cut := cutPoint([]byte(l))
		s.Emit(l[:cut])
		l = l[cut:]
	}
	s.Emit(l)
}
