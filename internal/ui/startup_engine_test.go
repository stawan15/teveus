package ui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stawan15/teveus/internal/agent"
)

func TestStartsDisconnectedUntilAProviderIsConnected(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TEVEUS_CONFIG", dir)
	for _, p := range agent.Providers {
		for _, env := range p.EnvKeys {
			t.Setenv(env, "")
		}
	}
	os.WriteFile(filepath.Join(dir, "auth.json"), []byte("{}"), 0o600)
	if m := New(Config{Cwd: dir}); m.engine != "" {
		t.Fatalf("engine = %q, want disconnected", m.engine)
	}
	// With a saved key the API engine starts.
	agent.NewStore(dir).Save("openrouter", agent.Credential{Key: "k"})
	if m := New(Config{Cwd: dir}); m.engine != "api" {
		t.Fatalf("with key engine = %q, want api", m.engine)
	}
}
