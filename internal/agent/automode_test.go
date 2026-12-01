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
// do still ask, which is by design: each of them can destroy something the
// user can't get back, and a model that was talked into it by a web page
// shouldn't do it quietly.
func TestAutoStillAsksForTheDangerousCases(t *testing.T) {
	// A sibling of the working directory: unambiguously outside the project on
	// every platform, unlike a fixed "/tmp", which Windows maps into it.
	probeDir := t.TempDir()
	outside := filepath.Join(filepath.Dir(probeDir), filepath.Base(probeDir)+"-outside", "x")

	cases := []struct {
		name, tool, args, wantInPrompt string
	}{
		{"a credential store", "Bash", `{"command":"cat ~/.ssh/id_rsa"}`, ""},
		{"outside the project", "Write", `{"file_path": "` + outside + `", "content":"y"}`, "outside"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := &script{replies: []string{oaiToolCall("c1", tc.tool, tc.args), oaiText("ok")}}
			srv := httptest.NewServer(s.handler(t, `{"data":[]}`))
			defer srv.Close()
			r, _ := startEngine(t, "custom", Credential{BaseURL: srv.URL}, "custom/m", "auto")
			r.e.Send("go")
			r.until(true) // allow anything asked
			asked := false
			for _, ev := range r.events {
				if _, ok := ev.(*claude.PermissionRequest); ok {
					asked = true
				}
			}
			if !asked {
				t.Fatal("auto mode did not ask")
			}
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
