package main

import (
	"fmt"

	"github.com/kazu24z/nudge/internal/config"
	"github.com/spf13/cobra"
)

// newRemoveCmd creates the `nudge remove` cobra command.
func newRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <id>",
		Short: "Remove a reminder by ID",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id := args[0]

			cfg, err := config.Load()
			if err != nil {
				return err
			}

			var found bool
			filtered := cfg.Reminders[:0]
			for _, r := range cfg.Reminders {
				if r.ID == id {
					found = true
					continue
				}
				filtered = append(filtered, r)
			}

			if !found {
				return fmt.Errorf("reminder %q not found", id)
			}

			cfg.Reminders = filtered

			if err := config.Save(cfg); err != nil {
				return err
			}

			fmt.Printf("Removed reminder %s\n", id)
			return nil
		},
	}
}
