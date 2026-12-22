package agent

import (
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stawan15/teveus/internal/backend"
)

// Autopilot runs the ordinary work without asking: a write inside the
// project, and a normal command. Outside the project and credential stores are
// deliberately its call (SECURITY.md: "in every mode but autopilot"), so they
// are not asserted here.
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
		if pr, ok := ev.(*backend.PermissionRequest); ok {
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
