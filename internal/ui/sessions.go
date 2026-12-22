package ui

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/stawan15/teveus/internal/agent"
)

type savedSession struct {
	id      string
	title   string
	model   string
	updated time.Time
}

func sessionDir() string { return filepath.Join(configDir(), "sessions") }

func listAllSessions(cwd string) []savedSession {
	var out []savedSession
	for _, s := range agent.ListSessions(sessionDir(), cwd) {
		out = append(out, savedSession{id: s.ID, title: s.Title, model: s.Model, updated: s.Updated})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].updated.After(out[j].updated) })
	return out
}

func ago(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
	return t.Format("2 Jan")
}

func (m *Model) openResumePicker() {
	sessions := listAllSessions(m.cwd)
	if len(sessions) == 0 {
		m.note("no earlier conversations in this folder", false)
		return
	}
	var cs []choice
	for _, s := range sessions {
		s := s
		cs = append(cs, choice{label: s.title, value: s.id, desc: shortModel(s.model),
			key: ago(s.updated), run: func(m *Model) tea.Cmd { return m.resumeSession(s) }})
	}
	m.openPicker("Resume a conversation", cs, 0)
	m.pop.flat = true
}

// resumeSession reopens a saved conversation and shows its history.
func (m *Model) resumeSession(s savedSession) tea.Cmd {
	if m.busy {
		m.note("finish or interrupt the current turn first", false)
		return nil
	}
	if m.client != nil {
		m.client.Close()
	}
	m.blocks, m.tools, m.stream, m.todos, m.tasks = nil, map[string]*block{}, nil, nil, nil
	m.busy, m.perms, m.sessionID = false, nil, s.id
	m.cost, m.prevCost, m.context, m.tokIn, m.tokOut = 0, 0, 0, 0, 0
	m.promptedModel, m.noProvider = true, nil

	if sess, err := agent.LoadSession(sessionDir(), s.id); err == nil {
		m.replayAPI(sess.History)
		if sess.Model != "" {
			m.model = sess.Model
		}
	}
	cmd := m.start(s.id)
	m.add(&block{kind: kindInfo, text: "Resumed · " + ago(s.updated)})
	m.refresh()
	m.vp.GotoBottom()
	return cmd
}

func (m *Model) replayAPI(history []agent.Message) {
	m.turnSeq, m.opSeq = 0, 0
	for _, msg := range history {
		switch msg.Role {
		case "user":
			m.add(&block{kind: kindUser, text: msg.Text})
		case "assistant":
			if strings.TrimSpace(msg.Text) != "" {
				m.add(&block{kind: kindAssistant, text: msg.Text})
			}
			for _, tc := range msg.ToolCalls {
				m.addReplayTool(tc.ID, tc.Name, tc.Input)
			}
		case "tool":
			m.finishReplayTool(msg.ToolCallID, msg.Result, msg.IsError)
		}
	}
}

func (m *Model) addReplayTool(id, name string, input json.RawMessage) {
	var in map[string]any
	json.Unmarshal(input, &in)
	b := &block{kind: kindTool, id: id, name: name, input: in, state: toolDone}
	m.tools[id] = b
	m.add(b)
}

func (m *Model) finishReplayTool(id, result string, isErr bool) {
	if b := m.tools[id]; b != nil {
		b.result = result
		if isErr {
			b.state = toolFailed
		}
	}
}
