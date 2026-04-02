package notify

import (
	"strings"
	"testing"
)

// TestShowEmptyMessageReturnsError verifies that Show returns an error when the message is empty.
func TestShowEmptyMessageReturnsError(t *testing.T) {
	err := Show("", false)
	if err == nil {
		t.Fatal("expected error for empty message, got nil")
	}
}

func TestShowEmptyMessageBlockModeReturnsError(t *testing.T) {
	err := Show("", true)
	if err == nil {
		t.Fatal("expected error for empty message in block mode, got nil")
	}
}

// TestBuildCommandNonBlock verifies that the non-blocking command is constructed correctly.
func TestBuildCommandNonBlock(t *testing.T) {
	cmd, err := buildCommand("hello world", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	args := cmd.Args
	if len(args) == 0 {
		t.Fatal("expected non-empty args")
	}
	// Verify message appears in args
	found := false
	for _, a := range args {
		if strings.Contains(a, "hello world") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("message 'hello world' not found in command args: %v", args)
	}
}

// TestBuildCommandBlock verifies that the blocking command is constructed correctly.
func TestBuildCommandBlock(t *testing.T) {
	cmd, err := buildCommand("hello world", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	args := cmd.Args
	if len(args) == 0 {
		t.Fatal("expected non-empty args")
	}
	// Verify message appears in args
	found := false
	for _, a := range args {
		if strings.Contains(a, "hello world") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("message 'hello world' not found in command args: %v", args)
	}
}

// TestBuildCommandNonBlockAndBlockDiffer verifies that non-block and block commands differ.
func TestBuildCommandNonBlockAndBlockDiffer(t *testing.T) {
	nonBlock, err := buildCommand("test", false)
	if err != nil {
		t.Fatalf("unexpected error building non-block command: %v", err)
	}
	block, err := buildCommand("test", true)
	if err != nil {
		t.Fatalf("unexpected error building block command: %v", err)
	}
	// The two commands must be different (different tools or different args)
	nonBlockArgs := nonBlock.Args
	blockArgs := block.Args
	same := len(nonBlockArgs) == len(blockArgs)
	if same {
		for i := range nonBlockArgs {
			if nonBlockArgs[i] != blockArgs[i] {
				same = false
				break
			}
		}
	}
	if same {
		t.Errorf("expected block and non-block commands to differ, but both are: %v", nonBlockArgs)
	}
}
