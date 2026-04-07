package main

import (
	"fmt"
	"io"
	"os"

	"github.com/kazu24z/nudge/internal/config"
	"github.com/spf13/cobra"
)

// printReminders writes the reminder list to w.
func printReminders(w io.Writer, reminders []config.Reminder) {
	if len(reminders) == 0 {
		fmt.Fprintln(w, "no reminders configured")
		return
	}

	fmt.Fprintf(w, "%-10s %-30s %-10s %-6s %-15s %s\n", "ID", "MESSAGE", "INTERVAL", "BLOCK", "DAYS", "ACTIVE HOURS")
	fmt.Fprintf(w, "%s\n", "--------------------------------------------------------------------------------------------")
	for _, r := range reminders {
		block := "false"
		if r.Block {
			block = "true"
		}
		activeHours := r.ActiveHours
		if activeHours == "" {
			activeHours = "(always)"
		}
		days := r.Days
		if days == "" {
			days = "-"
		}
		fmt.Fprintf(w, "%-10s %-30s %-10s %-6s %-15s %s\n",
			r.ID, r.Message, r.Interval.String(), block, days, activeHours)
	}
}

// newListCmd creates the `nudge list` cobra command.
func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all reminders",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			printReminders(os.Stdout, cfg.Reminders)
			return nil
		},
	}
}
