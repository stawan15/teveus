package backend

import (
	"encoding/json"
	"strings"
)

// Event is anything emitted by an engine during a conversation.
type Event interface{ isEvent() }

type Command struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	ArgumentHint string `json:"argumentHint"`
}

type ModelInfo struct {
	Value       string `json:"value"`
	DisplayName string `json:"displayName"`
	Description string `json:"description"`

	// Optional presentation hints from the API engine.
	Group     string   `json:"-"` // e.g. "OpenRouter · Anthropic"
	Meta      string   `json:"-"` // e.g. "200k · $3/$15"
	Free      bool     `json:"-"`
	Reasoning []string `json:"-"` // effort levels the provider listed, highest first
}

// Ready is the answer to our initialize request.
type Ready struct {
	Commands       []Command
	Models         []ModelInfo
	PermissionMode string
}

// Init is the system/init message sent at the start of each turn.
type Init struct {
	SessionID      string
	Model          string
	Cwd            string
	PermissionMode string
	Tools          []string
}

// Notice is something the engine says in the conversation that is neither a
// reply nor a state change: a setting it had to lower, for example.
type Notice struct{ Text string }

// Status reports a CLI state change such as a permission mode switch.
type Status struct {
	Status         string
	PermissionMode string
}

// BlockStart marks the start of a streamed content block ("text", "thinking", "tool_use").
type BlockStart struct {
	Kind     string
	ToolName string
}

// TextDelta is a chunk of streamed assistant text.
type TextDelta struct{ Text string }

type ContentBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
}

// ResultText flattens a tool_result's content, which is either a string or
// a list of content blocks.
func (b ContentBlock) ResultText() string {
	if len(b.Content) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(b.Content, &s) == nil {
		return s
	}
	var parts []ContentBlock
	if json.Unmarshal(b.Content, &parts) == nil {
		var out []string
		for _, p := range parts {
			if p.Type == "text" {
				out = append(out, p.Text)
			} else if p.Type != "" {
				out = append(out, "["+p.Type+"]")
			}
		}
		return strings.Join(out, "\n")
	}
	return string(b.Content)
}

type Usage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}

// Context is the prompt size the model saw for this request.
func (u Usage) Context() int {
	return u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens
}

// AssistantMessage carries completed assistant content blocks. Parent is set
// when the message comes from a subagent.
type AssistantMessage struct {
	Parent string
	Blocks []ContentBlock
	Usage  *Usage
}

// ToolProgress carries live tail output while a long-running tool (e.g. Bash)
// is still executing.
type ToolProgress struct {
	ToolUseID string
	Output    string
}

// ToolResults carries tool_result blocks returned to the model.
type ToolResults struct {
	Parent  string
	Results []ContentBlock
}

type PermissionRequest struct {
	RequestID   string
	ToolName    string
	ToolUseID   string
	Description string
	Input       json.RawMessage
	Suggestions json.RawMessage
	AlwaysLabel string // what "always allow" does, when the engine says
}

// UserMessage is something the user said that entered a turn already running.
// The UI shows it in the transcript where it landed, not at the end of the turn.
type UserMessage struct{ Text string }

// Compacted says the conversation was replaced by a summary to free context.
type Compacted struct {
	Auto      bool // the engine did it because the context was nearly full
	PreTokens int  // context size before
}

// ContextUsage reports live context-window utilization and optional plan tier.
type ContextUsage struct {
	Used int
	Size int
	Tier string
}

// Result ends a turn.
type Result struct {
	Subtype    string
	IsError    bool
	Text       string
	CostUSD    float64
	DurationMS int64
	NumTurns   int
	Usage      Usage
}

// ControlResult answers one of our control requests. Tag is the prefix of
// the request ID ("mode", "model", ...).
type ControlResult struct {
	Tag   string
	Error string
	Body  json.RawMessage
}

type Exited struct {
	Err       error
	Stderr    string
	Requested bool // we closed it ourselves
}

// Unknown lines are surfaced so nothing is silently lost while debugging.
type Unknown struct{ Line string }

func (Ready) isEvent()              {}
func (Init) isEvent()               {}
func (Status) isEvent()             {}
func (Notice) isEvent()             {}
func (BlockStart) isEvent()         {}
func (TextDelta) isEvent()          {}
func (AssistantMessage) isEvent()   {}
func (ToolProgress) isEvent()       {}
func (ToolResults) isEvent()        {}
func (*PermissionRequest) isEvent() {}
func (ContextUsage) isEvent()       {}
func (UserMessage) isEvent()        {}
func (Compacted) isEvent()          {}
func (Result) isEvent()             {}
func (ControlResult) isEvent()      {}
func (Exited) isEvent()             {}
func (Unknown) isEvent()            {}
