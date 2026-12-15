package qemu

import "strings"

// Command holds an executable path and its structured arguments.
type Command struct {
	Executable string
	Arguments  []string
}

// NewCommand creates a command without shell concatenation.
func NewCommand(executable string, args ...string) Command {
	return Command{Executable: executable, Arguments: append([]string(nil), args...)}
}

// Parts returns the executable followed by its arguments.
func (c Command) Parts() []string {
	return append([]string{c.Executable}, c.Arguments...)
}

// String renders the command for logging only.
func (c Command) String() string {
	return strings.Join(c.Parts(), " ")
}
