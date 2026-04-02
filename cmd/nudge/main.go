package main

import (
	"os"

	"github.com/kazu24z/nudge/internal/config"
	"github.com/spf13/cobra"
)

func main() {
	root := &cobra.Command{
		Use:   "nudge",
		Short: "nudge CLI - manage health reminders",
	}

	root.AddCommand(
		newAddCmd(defaultAddRun),
		newEditCmd(defaultEditRun, config.Load, config.Save),
		newRemoveCmd(),
		newListCmd(),
		newStartCmd(),
		newStopCmd(),
		newPauseCmd(),
		newResumeCmd(),
		newStatusCmd(),
		newReloadCmd(),
		newInstallCmd(),
		newUninstallCmd(),
	)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
