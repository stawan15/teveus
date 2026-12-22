package agent

import (
	"encoding/json"

	"github.com/stawan15/teveus/internal/backend"
	"net/http/httptest"
	"strings"
	"testing"
)

// cutToolCall is a tool call whose arguments are cut off: the stream ends
// mid-JSON, which is what a provider does when it hits its output limit or the
// connection drops. DeepSeek does it often enough to matter.
func cutToolCall(id, name, partialArgs string) string {
	a, _ := json.Marshal(partialArgs)
	return strings.Join([]string{
		oaiChunk(`{"tool_calls":[{"index":0,"id":"` + id + `","function":{"name":"` + name + `","arguments":` + string(a) + `}}]}`),
		`data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}],"usage":{"prompt_tokens":100,"completion_tokens":20}}`,
		`data: [DONE]`,
	}, "\n")
}

// The turn has to say what went wrong and keep going, not fail silently with
// a tool that received empty arguments.
func TestCutToolArgumentsSayWhatHappened(t *testing.T) {
	s := &script{replies: []string{
		cutToolCall("c1", "Read", `{"file_path": "/tmp/a`), // truncated
		oaiText("done."),
	}}
	srv := httptest.NewServer(s.handler(t, `{"data":[]}`))
	defer srv.Close()
	r, _ := startEngine(t, "custom", Credential{BaseURL: srv.URL}, "custom/m", "auto")
	r.e.Send("read the file")
	res := r.until(true)
	if res.IsError {
		t.Fatalf("the turn failed: %+v", res)
	}
	// The model is told the arguments were unusable, so it retries rather than
	// guessing why Read did nothing.
	var told string
	for _, ev := range r.events {
		tr, ok := ev.(backend.ToolResults)
		if !ok {
			continue
		}
		for _, c := range tr.Results {
			var text string
			if json.Unmarshal(c.Content, &text) == nil {
				told += text
			}
			told += c.Text
		}
	}
	if !strings.Contains(strings.ToLower(told), "cut off") {
		t.Errorf("the model was told %q; it can't tell the call was cut off", told)
	}
}

// parseInput must not silently hand a tool an empty argument set.
func TestParseInputReportsBrokenJSON(t *testing.T) {
	if _, err := parseInputChecked(json.RawMessage(`{"file_path": "/tmp/a`)); err == nil {
		t.Fatal("a truncated argument object was accepted")
	}
	if _, err := parseInputChecked(json.RawMessage(`{}`)); err != nil {
		t.Errorf("empty object rejected: %v", err)
	}
	if _, err := parseInputChecked(nil); err != nil {
		t.Errorf("no input rejected: %v", err)
	}
}

// A provider that keeps returning empty replies must still end the turn, but
// it should not report success with nothing done.
func TestEmptyRepliesAreBounded(t *testing.T) {
	var replies []string
	for i := 0; i < 6; i++ {
		replies = append(replies, oaiText(""))
	}
	s := &script{replies: replies}
	srv := httptest.NewServer(s.handler(t, `{"data":[]}`))
	defer srv.Close()
	r, _ := startEngine(t, "custom", Credential{BaseURL: srv.URL}, "custom/m", "auto")
	r.e.Send("do something")
	res := r.until(true)
	// Two nudges, then it gives up; either way it must return rather than hang.
	t.Logf("after %d requests: error=%v text=%q", len(s.requests), res.IsError, res.Text)
	if len(s.requests) > 4 {
		t.Errorf("%d requests: the nudges are not bounded", len(s.requests))
	}
}
