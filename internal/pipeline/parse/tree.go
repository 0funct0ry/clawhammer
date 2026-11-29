// Package parse decodes Pipeline files (YAML and TOML) into one position-annotated
// generic tree, then binds that tree onto the model with a single binder so both
// formats give identical errors and positions (ADR 0008).
package parse

import (
	"sort"
	"strings"
)

// Pos is a 1-based line and a 1-based column counted in Unicode code points.
type Pos struct{ Line, Col int }

// Severity of a diagnostic.
const (
	SevError   = "error"
	SevWarning = "warning"
	SevInfo    = "info"
)

// Diag is one validation finding (SPEC §13.7 plus severity and file).
type Diag struct {
	File     string `json:"file,omitempty"`
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Pointer  string `json:"pointer"`
	Line     int    `json:"line"`
	Col      int    `json:"col"`
	Message  string `json:"message"`
	Hint     string `json:"hint,omitempty"`
}

// Kind is the shape of a tree node.
type Kind int

// Node kinds.
const (
	Map Kind = iota
	Seq
	Scalar
)

// ScalarKind is the type of a scalar node.
type ScalarKind int

// Scalar kinds.
const (
	String ScalarKind = iota
	Int
	Float
	Bool
	Null
	Other // dates and times
)

func (s ScalarKind) String() string {
	return [...]string{"string", "integer", "float", "boolean", "null", "date/time"}[s]
}

// Field is one key/value pair of a Map node.
type Field struct {
	Key    string
	KeyPos Pos
	Value  *Node
}

// Node is the generic tree node.
type Node struct {
	Kind   Kind
	Pos    Pos
	Fields []Field // Map
	Items  []*Node // Seq
	SK     ScalarKind
	Str    string // String value, or raw text for other scalars
	Q      int    // opening quote width of a quoted string
	I      int64
	F      float64
	B      bool
	// defined marks TOML tables created by a header (for duplicate detection).
	defined bool
	// sealed marks inline tables, which cannot be extended.
	sealed bool
}

func (n *Node) get(key string) (*Node, int) {
	for i, f := range n.Fields {
		if f.Key == key {
			return f.Value, i
		}
	}
	return nil, -1
}

// Span locates a pointer in the source: the value and, for map members, the key.
type Span struct {
	Line, Col       int
	KeyLine, KeyCol int
	// Q is the width of the opening quote of a string value (0 for plain scalars).
	Q int
}

// SourceMap maps JSON Pointers (RFC 6901) to source positions.
type SourceMap map[string]Span

// Lookup returns the position of pointer, trying parents when it is unknown.
func (m SourceMap) Lookup(pointer string) (Span, bool) {
	for {
		if s, ok := m[pointer]; ok {
			return s, true
		}
		i := strings.LastIndex(pointer, "/")
		if i < 0 {
			return Span{Line: 1, Col: 1}, false
		}
		pointer = pointer[:i]
	}
}

func escape(s string) string {
	s = strings.ReplaceAll(s, "~", "~0")
	return strings.ReplaceAll(s, "/", "~1")
}

// lineIndex converts byte offsets to line and code-point columns.
type lineIndex struct {
	src    []byte
	starts []int
}

func newLineIndex(src []byte) *lineIndex {
	li := &lineIndex{src: src, starts: []int{0}}
	for i, b := range src {
		if b == '\n' {
			li.starts = append(li.starts, i+1)
		}
	}
	return li
}

func (li *lineIndex) pos(off int) Pos {
	if off > len(li.src) {
		off = len(li.src)
	}
	line := sort.Search(len(li.starts), func(i int) bool { return li.starts[i] > off }) - 1
	col := 1
	for i := li.starts[line]; i < off; {
		if li.src[i] < 0x80 {
			i++
		} else {
			// advance one UTF-8 sequence
			i++
			for i < off && li.src[i]&0xC0 == 0x80 {
				i++
			}
		}
		col++
	}
	return Pos{line + 1, col}
}

// treeErr is a fatal decode problem carrying its own code.
type treeErr struct {
	code, msg, hint string
	pos             Pos
}

func (e *treeErr) Error() string { return e.msg }

// Limits (ELABORATION §4).
const (
	maxDepth       = 32
	maxAliasNodes  = 10000
	maxStringBytes = 64 << 10
)
