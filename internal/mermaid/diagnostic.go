package mermaid

import "fmt"

// DiagnosticError describes why a Mermaid source could not be rendered.
type DiagnosticError struct {
	Type    string
	Line    int
	Message string
}

func (e *DiagnosticError) Error() string {
	if e.Line <= 0 {
		return fmt.Sprintf("mermaid %s: %s", e.Type, e.Message)
	}
	return fmt.Sprintf("mermaid %s (line %d): %s", e.Type, e.Line, e.Message)
}

func diagnose(typ string, line int, format string, args ...any) error {
	return &DiagnosticError{Type: typ, Line: line, Message: fmt.Sprintf(format, args...)}
}
