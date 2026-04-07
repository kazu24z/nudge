package main

import (
	"testing"
)

// --- parsePreselected tests ---

func TestParsePreselectedEmpty(t *testing.T) {
	got := parsePreselected("")
	if len(got) != 0 {
		t.Errorf("parsePreselected(%q): got %v, want empty slice", "", got)
	}
}

func TestParsePreselectedSingle(t *testing.T) {
	got := parsePreselected("mon")
	if len(got) != 1 || got[0] != "mon" {
		t.Errorf("parsePreselected(%q): got %v, want [mon]", "mon", got)
	}
}

func TestParsePreselectedMultiple(t *testing.T) {
	got := parsePreselected("mon,fri")
	if len(got) != 2 || got[0] != "mon" || got[1] != "fri" {
		t.Errorf("parsePreselected(%q): got %v, want [mon fri]", "mon,fri", got)
	}
}

func TestParsePreselectedTrimsSpacesAndLowercases(t *testing.T) {
	got := parsePreselected(" Mon , FRI ")
	if len(got) != 2 || got[0] != "mon" || got[1] != "fri" {
		t.Errorf("parsePreselected(%q): got %v, want [mon fri]", " Mon , FRI ", got)
	}
}

func TestParsePreselectedSkipsEmptyEntries(t *testing.T) {
	got := parsePreselected("mon,,fri,")
	if len(got) != 2 || got[0] != "mon" || got[1] != "fri" {
		t.Errorf("parsePreselected(%q): got %v, want [mon fri]", "mon,,fri,", got)
	}
}

// --- pickDays non-TTY test ---

func TestPickDaysNonTTY(t *testing.T) {
	// CI environments are not TTY, so pickDays should return an error
	_, err := pickDays("")
	if err == nil {
		t.Error("pickDays in non-TTY should return error, got nil")
	}
}
