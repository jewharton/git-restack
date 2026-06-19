package git

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// CommandError represents an error that occurred when attempting to execute a Git command.
type CommandError struct {
	args   []string
	stdout string
	stderr string
	err    error
}

// Error implements the error interface.
func (cmdErr *CommandError) Error() string {
	var exitErr *exec.ExitError
	if !errors.As(cmdErr.err, &exitErr) {
		return fmt.Sprintf("%s: %s", cmdErr.command(), cmdErr.err.Error())
	}

	var msg string
	if !exitErr.ProcessState.Exited() {
		// killed by a signal
		msg = exitErr.Error()
	} else {
		msg = strings.TrimSpace(cmdErr.stderr)
		if msg == "" {
			msg = strings.TrimSpace(cmdErr.stdout)
		}
		if msg == "" {
			msg = exitErr.Error()
		}
	}

	return fmt.Sprintf("%s: %s", cmdErr.command(), msg)
}

func (cmdErr *CommandError) command() string {
	return "git " + strings.Join(cmdErr.args, " ")
}

// Unwrap unwraps the underlying error.
func (cmdErr *CommandError) Unwrap() error {
	return cmdErr.err
}
