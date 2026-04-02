package notify

import (
	"errors"
	"os/exec"
)

// Show displays a notification message.
// blockMode=true: blocks until the user presses Done.
// blockMode=false: shows the notification and returns immediately.
func Show(message string, blockMode bool) error {
	if message == "" {
		return errors.New("notify: message must not be empty")
	}
	cmd, err := buildCommand(message, blockMode)
	if err != nil {
		return err
	}
	return cmd.Run()
}

// buildCommand constructs the exec.Cmd for the notification without running it.
// This is the testable seam that lets tests inspect the command arguments.
func buildCommand(message string, blockMode bool) (*exec.Cmd, error) {
	return platformBuildCommand(message, blockMode)
}
