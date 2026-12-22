package ui

import (
	"testing"

	"github.com/stawan15/teveus/internal/agent"
)

func TestReplayAPIResetsLedgerCounters(t *testing.T) {
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	m := New(Config{Dark: true})
	m.turnSeq, m.opSeq = 5, 7
	m.replayAPI([]agent.Message{
		{Role: "user", Text: "one"},
		{Role: "assistant", Text: "answer", ToolCalls: []agent.ToolCall{
			{ID: "t1", Name: "Bash", Input: []byte(`{"command":"ls"}`)},
		}},
		{Role: "tool", ToolCallID: "t1", Result: "ok"},
		{Role: "user", Text: "two"},
		{Role: "assistant", Text: "two answer"},
	})
	if m.turnSeq != 2 || m.opSeq != 1 {
		t.Fatalf("replayed counters = turn %d op %d, want 2 and 1", m.turnSeq, m.opSeq)
	}
	for i, want := range []int{1, 1, 0, 2, 2} {
		if got := m.blocks[i].turn; got != want {
			t.Fatalf("block %d turn = %d, want %d", i, got, want)
		}
	}
	if got := m.blocks[2].op; got != 1 {
		t.Fatalf("replayed tool op = %d, want 1", got)
	}
}

func TestRecountLedgerAfterUndo(t *testing.T) {
	t.Setenv("TEVEUS_CONFIG", t.TempDir())
	m := New(Config{Dark: true})
	m.blocks = []*block{
		{kind: kindUser, turn: 1},
		{kind: kindTool, op: 2},
		{kind: kindUser, turn: 2},
		{kind: kindTool, op: 4},
	}
	m.turnSeq, m.opSeq = 2, 4
	m.blocks = m.blocks[:2]
	m.recountLedger()
	if m.turnSeq != 1 || m.opSeq != 2 {
		t.Fatalf("recounted counters = turn %d op %d, want 1 and 2", m.turnSeq, m.opSeq)
	}
}
