// Package cliexit lets a command ask Execute to exit with a specific code.
package cliexit

import "fmt"

// Error makes the process exit with Code without printing a message.
type Error struct{ Code int }

func (e *Error) Error() string { return fmt.Sprintf("exit status %d", e.Code) }
