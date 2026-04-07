package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/x/term"
)

// parsePreselected parses a comma-separated days string into a slice.
// It trims spaces, lowercases, and skips empty entries.
func parsePreselected(s string) []string {
	if s == "" {
		return nil
	}
	var result []string
	for _, d := range strings.Split(s, ",") {
		d = strings.TrimSpace(strings.ToLower(d))
		if d != "" {
			result = append(result, d)
		}
	}
	return result
}

// pickDays displays a TUI multi-select for day-of-week selection.
// preselected is the current days string (e.g. "mon,fri") for pre-selecting in edit mode.
// Returns the selected days as a comma-separated string (empty means every day).
func pickDays(preselected string) (string, error) {
	if !term.IsTerminal(os.Stdin.Fd()) {
		return "", fmt.Errorf("interactive mode requires a terminal; use -d 'mon,wed,fri' instead")
	}

	selected := parsePreselected(preselected)

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("通知する曜日を選択してください").
				Options(
					huh.NewOption("月曜日 (Mon)", "mon"),
					huh.NewOption("火曜日 (Tue)", "tue"),
					huh.NewOption("水曜日 (Wed)", "wed"),
					huh.NewOption("木曜日 (Thu)", "thu"),
					huh.NewOption("金曜日 (Fri)", "fri"),
					huh.NewOption("土曜日 (Sat)", "sat"),
					huh.NewOption("日曜日 (Sun)", "sun"),
				).
				Value(&selected),
		),
	)

	if err := form.Run(); err != nil {
		return "", err
	}

	return strings.Join(selected, ","), nil
}
