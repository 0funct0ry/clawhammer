// Package expr implements the Pipeline expression language (SPEC §13.4,
// ELABORATION §9): a hand-written lexer and Pratt parser, a static checker, a
// terminating evaluator and `${ expr }` interpolation. It has no dependencies
// beyond internal/glob.
package expr

import "fmt"

// Limits.
const (
	MaxSource = 1024
	MaxDepth  = 32
	MaxNodes  = 10000
)

// Error is an expression problem with its byte offset in the source string.
type Error struct {
	Code    string
	Msg     string
	Hint    string
	Off     int
	Warning bool
}

func (e *Error) Error() string { return e.Msg }

func errf(code string, off int, format string, a ...any) *Error {
	return &Error{Code: code, Off: off, Msg: fmt.Sprintf(format, a...)}
}

// Node is an AST node.
type Node interface{ Offset() int }

type (
	// Lit is a literal: nil, bool, float64 or string.
	Lit struct {
		Val any
		Off int
	}
	// Ident is a context or variable name.
	Ident struct {
		Name string
		Off  int
	}
	// Member is X.Name.
	Member struct {
		X    Node
		Name string
		Off  int
	}
	// Index is X[Idx].
	Index struct {
		X, Idx Node
		Off    int
	}
	// Call is Fn(Args...).
	Call struct {
		Fn   string
		Args []Node
		Off  int
	}
	// Unary is !X.
	Unary struct {
		Op  string
		X   Node
		Off int
	}
	// Binary is L Op R.
	Binary struct {
		Op   string
		L, R Node
		Off  int
	}
	// List is [a, b].
	List struct {
		Items []Node
		Off   int
	}
)

func (n *Lit) Offset() int    { return n.Off }
func (n *Ident) Offset() int  { return n.Off }
func (n *Member) Offset() int { return n.Off }
func (n *Index) Offset() int  { return n.Off }
func (n *Call) Offset() int   { return n.Off }
func (n *Unary) Offset() int  { return n.Off }
func (n *Binary) Offset() int { return n.Off }
func (n *List) Offset() int   { return n.Off }
