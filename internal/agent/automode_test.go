package agent

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stawan15/teveus/internal/claude"
)

// Auto mode runs the ordinary work without asking. These are the cases that
// do still ask, which is by design: each can destroy something the user can't
// get back, and a model talked into it by a web page shouldn't do it quietly.
func TestAutoStillAsksForTheDangerousCases(t *testing.T) {
	// The path is built from the engine's own directory: two t.TempDir() calls
	// are not reliably siblings on Windows (short names, different drives).
	run := func(t *testing.T, tool string, args func(dir string) string) bool {
		s := &script{replies: []string{oaiText("ok")}}
		srv := httptest.NewServer(s.handler(t, `{"data":[]}`))
		defer srv.Close()
		// One engine to learn the directory, then a fresh one for the turn.
		_, dir := startEngine(t, "custom", Credential{BaseURL: srv.URL}, "custom/m", "auto")
		s.replies = []string{oaiToolCall("c1", tool, args(dir)), oaiText("ok")}
		r, _ := startEngine(t, "custom", Credential{BaseURL: srv.URL}, "custom/m", "auto")
		r.e.Send("go")
		r.until(true)
		for _, ev := range r.events {
			if _, ok := ev.(*claude.PermissionRequest); ok {
				return true
			}
		}
		return false
	}

	t.Run("a credential store", func(t *testing.T) {
		if !run(t, "Bash", func(string) string { return `{"command":"cat ~/.ssh/id_rsa"}` }) {
			t.Fatal("auto mode did not ask")
		}
	})
	t.Run("outside the project", func(t *testing.T) {
		// Beside the working directory: unambiguously outside it on every OS.
		if !run(t, "Write", func(dir string) string {
			out := filepath.Join(filepath.Dir(dir), filepath.Base(dir)+"-outside", "x.txt")
			return `{"file_path": "` + out + `", "content":"y"}`
		}) {
			t.Fatal("auto mode did not ask")
		}
	})
}

// And the ordinary work does not: a write inside the project, and a normal
// command.
func TestAutoDoesNotAskForOrdinaryWork(t *testing.T) {
	s := &script{replies: []string{
		oaiToolCall("c1", "Write", `{"file_path":"a.txt","content":"hi"}`),
		oaiToolCall("c2", "Bash", `{"command":"echo hi"}`),
		oaiText("done"),
	}}
	srv := httptest.NewServer(s.handler(t, `{"data":[]}`))
	defer srv.Close()
	r, dir := startEngine(t, "custom", Credential{BaseURL: srv.URL}, "custom/m", "auto")
	r.e.Send("do it")
	res := r.until(true)
	if res.IsError {
		t.Fatalf("result: %+v", res)
	}
	for _, ev := range r.events {
		if pr, ok := ev.(*claude.PermissionRequest); ok {
			t.Fatalf("auto asked for %s", pr.ToolName)
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, "a.txt")); err != nil || !strings.Contains(string(b), "hi") {
		t.Errorf("file = %q %v", b, err)
	}
}

// The reply the model gets names what to do, so a cut-off call is retried
// properly rather than the same way.
func TestTruncatedCallSaysToSendItAgain(t *testing.T) {
	s := &script{replies: []string{
		cutToolCall("c1", "Write", `{"file_path":"big.txt","content":"x`),
		oaiText("done."),
	}}
	srv := httptest.NewServer(s.handler(t, `{"data":[]}`))
	defer srv.Close()
	r, _ := startEngine(t, "custom", Credential{BaseURL: srv.URL}, "custom/m", "auto")
	r.e.Send("write it")
	r.until(true)
	told := fmt.Sprint(s.requests[1]["messages"])
	for _, want := range []string{"cut off", "again"} {
		if !strings.Contains(told, want) {
			t.Errorf("the model was told %q, which lacks %q", told, want)
		}
	}
}
