package agent

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stawan15/teveus/internal/backend"
)

// A Task call must run a subagent with read-only tools, nest its events under
// the Task call's ID, and put its report in the tool result the main model
// reads.
func TestTaskRunsASubagent(t *testing.T) {
	s := &script{replies: []string{
		// The main model asks for a subagent.
		oaiToolCall("call-1", "Task", `{"description":"find the parser","prompt":"find the parser code"}`),
		// The subagent searches, then reports.
		oaiToolCall("sub-1", "Glob", `{"pattern":"**/parser*.go"}`),
		oaiText("The parser lives in parser.go."),
		// The main model answers with what the subagent found.
		oaiText("It is in parser.go."),
	}}
	srv := httptest.NewServer(s.handler(t, `{"data":[]}`))
	defer srv.Close()

	r, dir := startEngine(t, "openai", Credential{Key: "k", BaseURL: srv.URL}, "openai/m", "auto")
	writeFile(t, filepath.Join(dir, "parser.go"), "package p\n")
	r.e.Send("where is the parser?")
	res := r.until(true)
	if res.IsError {
		t.Fatalf("turn failed: %s", res.Text)
	}

	// The subagent's Glob must be nested under the Task call.
	nested := 0
	for _, ev := range r.events {
		if am, ok := ev.(backend.AssistantMessage); ok && am.Parent == "call-1" {
			for _, b := range am.Blocks {
				if b.Type == "tool_use" && b.Name == "Glob" {
					nested++
				}
			}
		}
	}
	if nested != 1 {
		t.Fatalf("subagent's Glob was not nested under the Task call: %d", nested)
	}

	// The report must come back as the Task tool's result.
	report := ""
	for _, ev := range r.events {
		if tr, ok := ev.(backend.ToolResults); ok && tr.Parent == "" {
			for _, b := range tr.Results {
				if b.ToolUseID == "call-1" {
					report = b.ResultText()
				}
			}
		}
	}
	if !strings.Contains(report, "parser.go") {
		t.Fatalf("the subagent's report did not reach the main model: %q", report)
	}
}

// A subagent must not be able to change anything: no Write, no Edit, no shell.
func TestSubagentGetsOnlyReadOnlyTools(t *testing.T) {
	e, _ := Start(Options{Cwd: t.TempDir(), Model: "openai/m", Mode: "auto",
		Store: NewStore(t.TempDir())})
	defer e.Close()
	names := map[string]bool{}
	for _, tl := range e.subagentTools() {
		names[tl.def.Name] = true
	}
	for _, forbidden := range []string{"Write", "Edit", "Bash", "Task", "NotebookEdit"} {
		if names[forbidden] {
			t.Errorf("subagent was given %s", forbidden)
		}
	}
	for _, want := range []string{"Read", "Grep", "Glob"} {
		if !names[want] {
			t.Errorf("subagent is missing %s", want)
		}
	}
}

// A subagent that has to follow a skill's steps (a checklist, an output
// format) must be able to load it, and must be told it exists.
func TestSubagentCanLoadSkills(t *testing.T) {
	isolateHome(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".agents/skills/review/SKILL.md"), "---\nname: review\ndescription: Review a diff\n---\nRead every hunk twice.")
	e, _ := Start(Options{Cwd: dir, Model: "openai/m", Mode: "auto", Store: NewStore(t.TempDir())})
	defer e.Close()

	names := map[string]bool{}
	for _, tl := range e.subagentTools() {
		names[tl.def.Name] = true
	}
	if !names["Skill"] {
		t.Fatal("subagent cannot load a skill")
	}
	if !strings.Contains((&subConv{e: e}).system(), "Review a diff") {
		t.Fatal("subagent was not told which skills exist")
	}
}

func TestSubagentGetsProjectInstructions(t *testing.T) {
	isolateHome(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "AGENTS.md"), "Never use package foo; cite path:line.")
	e := &Engine{opts: Options{Cwd: dir}}
	sub := &subConv{e: e, box: NewToolbox(dir)}
	if got := sub.system(); !strings.Contains(got, "Never use package foo") {
		t.Fatalf("subagent system prompt lacks AGENTS.md:\n%s", got)
	}
}

func TestSubagentReadsDoNotSatisfyMainReadBeforeEdit(t *testing.T) {
	s := &script{replies: []string{
		oaiToolCall("call-1", "Task", `{"description":"read a","prompt":"read a.txt"}`),
		oaiToolCall("sub-1", "Read", `{"file_path":"a.txt"}`),
		oaiText("read it"),
		oaiToolCall("main-1", "Edit", `{"file_path":"a.txt","old_string":"hello","new_string":"bye"}`),
		oaiText("done"),
	}}
	srv := httptest.NewServer(s.handler(t, `{"data":[]}`))
	defer srv.Close()
	r, dir := startEngine(t, "openai", Credential{Key: "k", BaseURL: srv.URL}, "openai/m", "auto")
	writeFile(t, filepath.Join(dir, "a.txt"), "hello\n")
	r.e.Send("do it")
	if res := r.until(true); res.IsError {
		t.Fatalf("turn failed: %s", res.Text)
	}
	r.e.mu.Lock()
	var subRes, mainRes string
	for _, m := range r.e.history {
		if m.Role == "tool" && m.ToolCallID == "sub-1" {
			subRes = m.Result
		}
		if m.Role == "tool" && m.ToolCallID == "main-1" {
			mainRes = m.Result
		}
	}
	r.e.mu.Unlock()
	if strings.Contains(subRes, "Read") && strings.Contains(subRes, "before") {
		t.Fatalf("subagent's own read failed: %q", subRes)
	}
	if !strings.Contains(mainRes, "Read") {
		t.Fatalf("main edit was allowed after only a subagent read: %q", mainRes)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "a.txt"))
	if string(b) != "hello\n" {
		t.Fatalf("a.txt was changed: %q", b)
	}
}
