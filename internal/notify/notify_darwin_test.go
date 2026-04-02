//go:build darwin

package notify

import (
	"strings"
	"testing"
)

// TestBlockModeUsesOsascriptWithDoneButton verifies that block mode on darwin
// uses osascript with a "Done" button and no "Cancel" button.
func TestBlockModeUsesOsascriptWithDoneButton(t *testing.T) {
	cmd, err := buildCommand("take a break", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Must use osascript
	if cmd.Path == "" || !strings.HasSuffix(cmd.Path, "osascript") {
		t.Errorf("expected osascript, got path: %s, args: %v", cmd.Path, cmd.Args)
	}

	// Join all args to check content
	allArgs := strings.Join(cmd.Args, " ")

	// Must contain "Done" button
	if !strings.Contains(allArgs, "Done") {
		t.Errorf("block mode command must include 'Done' button, got args: %v", cmd.Args)
	}

	// Must NOT contain "Cancel" button
	if strings.Contains(allArgs, "Cancel") {
		t.Errorf("block mode command must NOT include 'Cancel' button, got args: %v", cmd.Args)
	}

	// Must use display dialog (not display notification) for blocking
	if !strings.Contains(allArgs, "display dialog") {
		t.Errorf("block mode must use 'display dialog', got args: %v", cmd.Args)
	}
}

// TestNonBlockModeUsesOsascriptNotification verifies that non-block mode on darwin
// uses osascript with display notification (not display dialog).
func TestNonBlockModeUsesOsascriptNotification(t *testing.T) {
	cmd, err := buildCommand("take a break", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Must use osascript
	if cmd.Path == "" || !strings.HasSuffix(cmd.Path, "osascript") {
		t.Errorf("expected osascript, got path: %s, args: %v", cmd.Path, cmd.Args)
	}

	// Join all args to check content
	allArgs := strings.Join(cmd.Args, " ")

	// Must use display notification (not display dialog) for non-blocking
	if !strings.Contains(allArgs, "display notification") {
		t.Errorf("non-block mode must use 'display notification', got args: %v", cmd.Args)
	}

	// Must NOT block with a dialog
	if strings.Contains(allArgs, "display dialog") {
		t.Errorf("non-block mode must NOT use 'display dialog', got args: %v", cmd.Args)
	}
}

// TestBlockModeMessageAppearsInScript verifies the message is embedded in the script.
func TestBlockModeMessageAppearsInScript(t *testing.T) {
	msg := "stand up and stretch"
	cmd, err := buildCommand(msg, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	allArgs := strings.Join(cmd.Args, " ")
	if !strings.Contains(allArgs, msg) {
		t.Errorf("message %q not found in command args: %v", msg, cmd.Args)
	}
}
