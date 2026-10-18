package main

import (
	"testing"
	"time"
)

// TestRunJobSuccess verifies that a standard successful command returns exit code 0
func TestRunJobSuccess(t *testing.T) {
	result := runjob("echo 'hello test'", 2*time.Second)

	if result.ExitCode != 0 {
		t.Errorf("Expected exit code 0, got %d", result.ExitCode)
	}

	if result.Output != "hello test\n" {
		t.Errorf("Expected output 'hello test\n', got %q", result.Output)
	}
}

// TestRunJobTimeout verifies that a slow command exceeding its limit returns exit code -1
func TestRunJobTimeout(t *testing.T) {
	// Give sleep 5 a tight 300 millisecond timeout limit
	result := runjob("sleep 5", 300*time.Millisecond)

	if result.ExitCode != -1 {
		t.Errorf("Expected timeout exit code -1, got %d", result.ExitCode)
	}
}

// TestRunJobNonZeroExit verifies that failing commands or explicit exits return non-zero exit codes
func TestRunJobNonZeroExit(t *testing.T) {
	result := runjob("exit 3", 2*time.Second)

	if result.ExitCode != 3 {
		t.Errorf("Expected exit code 3, got %d", result.ExitCode)
	}
}