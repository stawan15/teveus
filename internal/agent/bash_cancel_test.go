//go:build !windows

package agent

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestRunBashCancelReturnsPromptly(t *testing.T) {
	box := &Toolbox{Cwd: t.TempDir()}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(60 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	_, err := runBash(ctx, box, map[string]any{"command": "sleep 30"})
	elapsed := time.Since(start)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "interrupted") {
		t.Fatalf("expected interrupted error, got %v", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("runBash took too long to cancel: %v", elapsed)
	}
}

func TestRunBashCancelWithOpenPipeChildReturnsPromptly(t *testing.T) {
	box := &Toolbox{Cwd: t.TempDir()}
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(60 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	// Spawns a child that inherits stdout/stderr; WaitDelay guarantees runBash
	// does not hang waiting for pipes to close after SIGKILL.
	_, err := runBash(ctx, box, map[string]any{"command": "(sleep 30) & wait"})
	elapsed := time.Since(start)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "interrupted") {
		t.Fatalf("expected interrupted error, got %v", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("runBash with child pipe took too long to cancel: %v", elapsed)
	}
}

func TestRunBashStreamsLiveProgress(t *testing.T) {
	box := &Toolbox{Cwd: t.TempDir()}
	var chunks []string
	ctx := withToolProgress(context.Background(), func(s string) {
		chunks = append(chunks, s)
	})
	out, err := runBash(ctx, box, map[string]any{"command": "echo step1; sleep 0.25; echo step2"})
	if err != nil {
		t.Fatalf("runBash failed: %v", err)
	}
	if !strings.Contains(out, "step1") || !strings.Contains(out, "step2") {
		t.Fatalf("unexpected output: %q", out)
	}
	if len(chunks) == 0 {
		t.Fatal("expected live progress callback to fire while Bash was running")
	}
}
