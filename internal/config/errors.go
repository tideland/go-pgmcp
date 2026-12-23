package config

import (
	"fmt"
	"strings"
)

// Violation describes a single problem found in a configuration.
//
// Implements: J-02@1/FR-03
//
// Follows: ADR-08@1
type Violation struct {
	// Key is the dotted configuration key, empty for file-level problems.
	Key string
	// Message explains what is wrong.
	Message string
}

// Error reports that a configuration could not be loaded or is invalid.
// It collects all violations found so they can be fixed at once.
//
// Implements: J-02@1/FR-03, J-02@1/FR-14
//
// Follows: ADR-08@1
type Error struct {
	// File is the name of the configuration file.
	File string
	// Violations lists every problem found.
	Violations []Violation
}

// Error returns all violations, one per line, prefixed with the file name.
//
// Implements: J-02@1/FR-03
//
// Follows: ADR-08@1
func (e *Error) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "invalid configuration %s:", e.File)
	for _, v := range e.Violations {
		if v.Key == "" {
			fmt.Fprintf(&b, "\n  %s", v.Message)
			continue
		}
		fmt.Fprintf(&b, "\n  %s: %s", v.Key, v.Message)
	}
	return b.String()
}
