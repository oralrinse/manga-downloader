// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"bytes"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestSignalContextStopIsIdempotent guards the sync.Once around the signal
// goroutine: runRoot defers stop and the download path may call it again.
func TestSignalContextStopIsIdempotent(t *testing.T) {
	ctx, stop := defaultSignalContext()
	stop()
	stop() // must not panic on a double close
	if ctx.Err() == nil {
		t.Fatal("stop() did not cancel the context")
	}
}

// TestSecondInterruptExitsImmediately is the P14 P0-1 acceptance test for the
// "unstoppable phase" case: one SIGINT asks nicely, a second one must end the
// process instead of waiting for a hung Chrome or a blocked syscall.
//
// It re-executes the test binary as a helper so the os.Exit(130) path can be
// observed from the outside; os.Exit in-process would take the test runner down.
func TestSecondInterruptExitsImmediately(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sending os.Interrupt to another process is not supported on Windows")
	}
	if os.Getenv("MD_SIGNAL_HELPER") == "1" {
		_, stop := defaultSignalContext()
		defer stop()
		time.Sleep(30 * time.Second)
		os.Exit(0) // only reached if the signal handling regressed
	}

	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("locating test binary: %v", err)
	}
	cmd := exec.Command(exe, "-test.run=TestSecondInterruptExitsImmediately")
	cmd.Env = append(os.Environ(), "MD_SIGNAL_HELPER=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("starting helper: %v", err)
	}
	defer func() { _ = cmd.Process.Kill() }()

	time.Sleep(500 * time.Millisecond)
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatalf("first interrupt: %v", err)
	}
	time.Sleep(500 * time.Millisecond)
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		t.Fatalf("second interrupt: %v", err)
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		code := cmd.ProcessState.ExitCode()
		if code != exitInterrupt {
			t.Fatalf("exit code = %d, want %d; stderr: %s", code, exitInterrupt, stderr.String())
		}
		_ = err
	case <-time.After(10 * time.Second):
		t.Fatalf("helper did not exit after two interrupts; stderr: %s", stderr.String())
	}

	if !strings.Contains(stderr.String(), "interrupted twice") {
		t.Fatalf("stderr does not explain the hard exit: %q", stderr.String())
	}
}
