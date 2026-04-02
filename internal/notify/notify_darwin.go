//go:build darwin

package notify

import "os/exec"

func platformBuildCommand(message string, blockMode bool) (*exec.Cmd, error) {
	if blockMode {
		script := `display dialog "` + message + `" buttons {"Done"} with title "nudge"`
		return exec.Command("osascript", "-e", script), nil
	}
	script := `display notification "` + message + `" with title "nudge"`
	return exec.Command("osascript", "-e", script), nil
}
