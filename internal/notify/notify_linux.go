//go:build linux

package notify

import "os/exec"

func platformBuildCommand(message string, blockMode bool) (*exec.Cmd, error) {
	if blockMode {
		return exec.Command("zenity", "--info", "--text="+message, "--ok-label=Done", "--title=nudge"), nil
	}
	return exec.Command("notify-send", "nudge", message), nil
}
