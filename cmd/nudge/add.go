package main

import (
	"fmt"
	"time"

	"github.com/kazu24z/nudge/internal/config"
	"github.com/spf13/cobra"
)

// addOptions holds the parsed flags for the add command.
type addOptions struct {
	message     string
	interval    string
	block       bool
	activeHours string
	days        string
}

// newAddCmd creates the `nudge add` cobra command.
// The run function is injectable for testing.
func newAddCmd(run func(addOptions) error) *cobra.Command {
	opts := addOptions{}

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a new reminder",
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.message == "" {
				return fmt.Errorf("flag --message/-m is required")
			}
			return run(opts)
		},
	}

	cmd.Flags().StringVarP(&opts.message, "message", "m", "", "reminder message (required)")
	cmd.Flags().StringVarP(&opts.interval, "interval", "i", "1h", "reminder interval (e.g. 30m, 1h)")
	cmd.Flags().BoolVarP(&opts.block, "block", "b", false, "block mode: wait for user acknowledgement")
	cmd.Flags().StringVarP(&opts.activeHours, "active-hours", "a", "", "active hours range (e.g. 09:00-18:00)")
	cmd.Flags().StringVarP(&opts.days, "days", "d", "", "days of week (e.g. mon,wed,fri)")
	cmd.Flags().Lookup("days").NoOptDefVal = "__tui__"

	return cmd
}

// defaultAddRun is the production run function for the add command.
func defaultAddRun(opts addOptions) error {
	d, err := time.ParseDuration(opts.interval)
	if err != nil {
		return fmt.Errorf("invalid interval %q: %w", opts.interval, err)
	}

	if err := config.ValidateActiveHours(opts.activeHours); err != nil {
		return err
	}

	days := opts.days
	if days == "__tui__" {
		picked, err := pickDays("")
		if err != nil {
			return err
		}
		days = picked
	}
	if days != "" {
		if err := config.ValidateDays(days); err != nil {
			return err
		}
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	r := config.Reminder{
		ID:          generateID(),
		Message:     opts.message,
		Interval:    d,
		Block:       opts.block,
		ActiveHours: opts.activeHours,
		Days:        days,
	}

	cfg.Reminders = append(cfg.Reminders, r)

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Printf("Added reminder %s: %q every %s\n", r.ID, r.Message, r.Interval)
	return nil
}
