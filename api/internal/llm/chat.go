package llm

import "context"

// ChatMessage 單一則對話訊息；assistant 可帶 ToolCalls，tool result 可帶 ToolCallID。
type ChatMessage struct {
	Role       string            `json:"role"`
	Content    string            `json:"content,omitempty"`
	ToolCalls  []ToolCallRequest `json:"tool_calls,omitempty"`
	ToolCallID string            `json:"tool_call_id,omitempty"`
}

// ToolDef 送給 Ollama 的工具定義。
type ToolDef struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

// ToolFunction 工具名稱、說明與參數 schema。
type ToolFunction struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters,omitempty"`
}

// ToolCallRequest 當 LLM 回傳 tool_calls 時，由後端解析出的單一 tool 呼叫（含 id、name 與 arguments 原始 JSON）。
type ToolCallRequest struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ChatStreamer 串流式聊天介面：將使用者訊息送交 LLM，並以 content delta 串流回傳。
type ChatStreamer interface {
	// StreamChat 傳入使用者訊息，回傳 content delta channel 與 error channel。
	StreamChat(ctx context.Context, userMessage string) (chunks <-chan string, errCh <-chan error)
	// StreamChatFromMessages 傳入多則訊息（如 user + assistant tool_calls + tool result），串流回傳助理回覆。
	StreamChatFromMessages(ctx context.Context, messages []ChatMessage) (chunks <-chan string, errCh <-chan error)
}

// ChatStreamerWithTools 支援 tool calling：可送 tools，並回傳 tool_calls 或純文字內容。
type ChatStreamerWithTools interface {
	ChatStreamer
	// ChatWithTools 送 messages 與 tools；若 LLM 回傳 tool_calls 則回傳 ToolCallRequest 且 content 為空；否則 content 為助理回覆文字。
	ChatWithTools(ctx context.Context, messages []ChatMessage, tools []ToolDef) (toolCall *ToolCallRequest, content string, err error)
}
