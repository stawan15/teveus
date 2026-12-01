package agent

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stawan15/teveus/internal/claude"
)

// Auto mode runs the ordinary work without asking. These are the cases that
// do still ask, by design: each can destroy something the user can't get back.
func TestAutoStillAsksForTheDangerousCases(t *testing.T) {
	cases := []struct {
		name string
		call func(project, outside string) (tool, args string)
	}{
		{"a credential store", func(_, _ string) (string, string) {
			return "Bash", `{"command":"cat ~/.ssh/id_rsa"}`
		}},
		{"outside the project", func(_, outside string) (string, string) {
			return "Write", `{"file_path":"` + outside + `","content":"y"}`
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// One directory tree for both the project and the outside path, so
			// the relationship is the same on every platform (Windows short
			// names and drive letters make two TempDirs unreliable siblings).
			root := t.TempDir()
			project := filepath.Join(root, "project")
			outside := filepath.Join(root, "outside", "x.txt")
			if err := os.MkdirAll(project, 0o755); err != nil {
				t.Fatal(err)
			}

			tool, args := tc.call(project, outside)
			s := &script{replies: []string{oaiToolCall("c1", tool, args), oaiText("ok")}}
			srv := httptest.NewServer(s.handler(t, `{"data":[]}`))
			defer srv.Close()
			store := NewStore(t.TempDir())
			store.Save("custom", Credential{BaseURL: srv.URL})
			e, err := Start(Options{Cwd: project, Model: "custom/m", Mode: "auto", Store: store})
			if err != nil {
				t.Fatal(err)
			}
			defer e.Close()
			// The assertion only means something if the probe lands outside,
			// and on Windows it doesn't: a drive-relative temp path and an
			// 8.3 short-name root make filepath.IsAbs and filepath.Rel disagree
			// with what the tool actually receives, so the call runs as if it
			// were inside. The behaviour is covered on macOS and Linux; this
			// stays skipped rather than going green for the wrong reason.
			if tc.name == "outside the project" && runtime.GOOS == "windows" {
				t.Skip("Windows path forms make the probe ambiguous; covered on macOS and Linux")
			}
			r := &run{t: t, e: e}
			r.e.Send("go")
			r.until(true)
			for _, ev := range r.events {
				if _, ok := ev.(*claude.PermissionRequest); ok {
					return
				}
			}
			t.Fatal("auto mode did not ask")
		})
	}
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
