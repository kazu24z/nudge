package main

import (
	"fmt"
	"time"

	"github.com/kazu24z/nudge/internal/config"
	"github.com/spf13/cobra"
)

// editOptions holds the parsed flags for the edit command.
// Each field uses a pointer so we can distinguish "not specified" from zero value.
type editOptions struct {
	message     string
	interval    string
	block       *bool
	activeHours string
	days        string
	daysChanged bool
}

// newEditCmd creates the `nudge edit` cobra command.
// load and save are injectable for testing.
func newEditCmd(
	run func(id string, opts editOptions, load func() (*config.Config, error), save func(*config.Config) error) error,
	load func() (*config.Config, error),
	save func(*config.Config) error,
) *cobra.Command {
	opts := editOptions{}
	var blockVal bool

	cmd := &cobra.Command{
		Use:   "edit <id>",
		Short: "Edit an existing reminder",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("block") {
				opts.block = &blockVal
			}
			if cmd.Flags().Changed("days") {
				opts.daysChanged = true
			}
			return run(args[0], opts, load, save)
		},
	}

	cmd.Flags().StringVarP(&opts.message, "message", "m", "", "reminder message")
	cmd.Flags().StringVarP(&opts.interval, "interval", "i", "", "reminder interval (e.g. 30m, 1h)")
	cmd.Flags().BoolVarP(&blockVal, "block", "b", false, "block mode: wait for user acknowledgement")
	cmd.Flags().StringVarP(&opts.activeHours, "active-hours", "a", "", "active hours range (e.g. 09:00-18:00)")
	cmd.Flags().StringVarP(&opts.days, "days", "d", "", "days of week (e.g. mon,wed,fri)")
	cmd.Flags().Lookup("days").NoOptDefVal = "__tui__"

	return cmd
}

// runEdit applies the edits from opts to the reminder identified by id in cfg, then saves.
func runEdit(id string, opts editOptions, cfg *config.Config, save func(*config.Config) error) error {
	idx := -1
	for i := range cfg.Reminders {
		if cfg.Reminders[i].ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return fmt.Errorf("reminder with id %q not found", id)
	}

	r := &cfg.Reminders[idx]

	if opts.message != "" {
		r.Message = opts.message
	}

	if opts.interval != "" {
		d, err := time.ParseDuration(opts.interval)
		if err != nil {
			return fmt.Errorf("invalid interval %q: %w", opts.interval, err)
		}
		r.Interval = d
	}

	if opts.block != nil {
		r.Block = *opts.block
	}

	if opts.activeHours != "" {
		if err := config.ValidateActiveHours(opts.activeHours); err != nil {
			return err
		}
		r.ActiveHours = opts.activeHours
	}

	if opts.daysChanged {
		if opts.days == "__tui__" {
			picked, err := pickDays(r.Days)
			if err != nil {
				return err
			}
			r.Days = picked
		} else
		if opts.days == "" {
			r.Days = ""
		} else {
			if err := config.ValidateDays(opts.days); err != nil {
				return err
			}
			r.Days = opts.days
		}
	}

	return save(cfg)
}

// defaultEditRun is the production run function for the edit command.
func defaultEditRun(id string, opts editOptions, load func() (*config.Config, error), save func(*config.Config) error) error {
	cfg, err := load()
	if err != nil {
		return err
	}
	if err := runEdit(id, opts, cfg, save); err != nil {
		return err
	}
	fmt.Printf("Updated reminder %s\n", id)
	return nil
}
