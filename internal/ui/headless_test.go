package ui

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stawan15/teveus/internal/agent"
)

func TestHeadlessRun(t *testing.T) {
	for _, v := range []string{"OPENAI_API_KEY", "ANTHROPIC_API_KEY", "GEMINI_API_KEY", "GOOGLE_API_KEY", "OPENROUTER_API_KEY", "OPENCODE_API_KEY"} {
		t.Setenv(v, "")
	}
	for _, mode := range []string{"auto", "plan", "acceptEdits", "default"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("TEVEUS_CONFIG", t.TempDir())
			srv := mockProvider(t)
			defer srv.Close()
			agent.NewStore(configDir()).Save("custom", agent.Credential{Key: "sk-test", BaseURL: srv.URL})
			dir := t.TempDir()
			var out, errs bytes.Buffer
			cfg := Config{Cwd: dir, Model: "custom/coder-large", Mode: mode}
			if err := RunHeadless(cfg, "make hello.txt", true, &out, &errs); err != nil {
				t.Fatalf("%v (%s)", err, errs.String())
			}
			var res HeadlessResult
			if err := json.Unmarshal(out.Bytes(), &res); err != nil {
				t.Fatalf("%v: %s", err, out.String())
			}
			_, err := os.Stat(filepath.Join(dir, "hello.txt"))
			if mode == "plan" {
				// Plan mode refuses edits without creating the file.
				if err == nil {
					t.Fatalf("plan mode should not write hello.txt: %+v", res)
				}
				return
			}
			// "auto" and legacy mode names ("acceptEdits", "default") normalise to auto.
			if err != nil || res.Result != "Created **hello.txt**." || res.InputTokens != 2500 || res.OutputTokens != 48 || res.Turns != 2 || res.Engine != "api" {
				t.Fatalf("result %+v (file: %v)", res, err)
			}
		})
	}
}
