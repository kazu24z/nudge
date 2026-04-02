package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/kazu24z/nudge/internal/config"
	"github.com/kazu24z/nudge/internal/ipc"
	"github.com/spf13/cobra"
)

// socketPath returns the Unix socket path for IPC.
func socketPath() string {
	return filepath.Join(config.ConfigDir(), "nudge.sock")
}

// newStartCmd creates the `nudge start` cobra command.
func newStartCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start the nudged daemon",
		RunE: func(cmd *cobra.Command, args []string) error {
			nudged, err := exec.LookPath("nudged")
			if err != nil {
				// Try alongside current binary
				self, err2 := os.Executable()
				if err2 == nil {
					candidate := filepath.Join(filepath.Dir(self), "nudged")
					if _, statErr := os.Stat(candidate); statErr == nil {
						nudged = candidate
					}
				}
				if nudged == "" {
					return fmt.Errorf("nudged binary not found: %w", err)
				}
			}

			proc := exec.Command(nudged)
			proc.Stdout = os.Stdout
			proc.Stderr = os.Stderr
			if err := proc.Start(); err != nil {
				return fmt.Errorf("failed to start nudged: %w", err)
			}
			fmt.Printf("nudged started (pid %d)\n", proc.Process.Pid)
			return nil
		},
	}
}

// newIPCCmd creates a cobra command that sends an IPC command to the daemon.
func newIPCCmd(use, short string, cmd ipc.Command) *cobra.Command {
	return &cobra.Command{
		Use:   use,
		Short: short,
		RunE: func(c *cobra.Command, args []string) error {
			resp, err := ipc.Send(socketPath(), cmd)
			if err != nil {
				return fmt.Errorf("failed to communicate with nudged: %w", err)
			}
			fmt.Println(resp.Message)
			return nil
		},
	}
}

// newStopCmd creates the `nudge stop` cobra command.
func newStopCmd() *cobra.Command {
	return newIPCCmd("stop", "Stop the nudged daemon", ipc.CmdStop)
}

// newPauseCmd creates the `nudge pause` cobra command.
func newPauseCmd() *cobra.Command {
	return newIPCCmd("pause", "Pause reminders", ipc.CmdPause)
}

// newResumeCmd creates the `nudge resume` cobra command.
func newResumeCmd() *cobra.Command {
	return newIPCCmd("resume", "Resume reminders", ipc.CmdResume)
}

// newStatusCmd creates the `nudge status` cobra command.
func newStatusCmd() *cobra.Command {
	return newIPCCmd("status", "Show daemon status", ipc.CmdStatus)
}

// newReloadCmd creates the `nudge reload` cobra command.
func newReloadCmd() *cobra.Command {
	return newIPCCmd("reload", "Reload config without restarting the daemon", ipc.CmdReload)
}
