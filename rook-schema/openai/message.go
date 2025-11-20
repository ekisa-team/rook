package openai

import "encoding/json"

// MessageRole identifies the sender of a message.
type MessageRole string

// Predefined openai message roles.
const (
	RoleSystem    MessageRole = "system"
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
	RoleTool      MessageRole = "tool"
)

// Message represents a single message in a conversation.
type Message struct {
	Role       MessageRole `json:"role"`
	Content    string      `json:"content"`
	Name       string      `json:"name,omitempty"`
	ToolCalls  []ToolCall  `json:"tool_calls,omitempty"`
	ToolCallID string      `json:"tool_call_id,omitempty"`
}

// ToJSON returns the JSON representation of the message.
func (m Message) ToMap() map[string]any {
	b, _ := json.Marshal(m)
	var result map[string]any
	_ = json.Unmarshal(b, &result)
	return result
}
