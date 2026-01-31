package llm

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

const chatTimeout = 120 * time.Second

// ollamaChatReq 對應 Ollama POST /api/chat 的 request body。
type ollamaChatReq struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
	Tools    []ToolDef     `json:"tools,omitempty"`
}

// ollamaChatRespLine NDJSON 每行結構；僅解析所需欄位。
type ollamaChatRespLine struct {
	Message *struct {
		Content   string                   `json:"content"`
		ToolCalls []ollamaToolCallFragment `json:"tool_calls"`
		Role      string                   `json:"role"`
	} `json:"message"`
	Done       bool   `json:"done"`
	DoneReason string `json:"done_reason"`
	Error      string `json:"error"`
}

// ollamaToolCallFragment 串流中單一 tool call 片段（arguments 可能為增量）。
type ollamaToolCallFragment struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function *struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// OllamaChat 實作 ChatStreamer，呼叫 Ollama POST /api/chat（stream: true）。
type OllamaChat struct {
	baseURL string
	model   string
	client  *http.Client
}

// NewOllamaChat 建立 Ollama chat 串流客戶端。
func NewOllamaChat(baseURL, model string) *OllamaChat {
	baseURL = strings.TrimSuffix(baseURL, "/")
	return &OllamaChat{
		baseURL: baseURL,
		model:   model,
		client:  &http.Client{Timeout: chatTimeout},
	}
}

// StreamChat 對 Ollama 發送 /api/chat（stream: true），依行讀取 NDJSON 並將 content delta 寫入 channel。
func (o *OllamaChat) StreamChat(ctx context.Context, userMessage string) (<-chan string, <-chan error) {
	return o.StreamChatFromMessages(ctx, []ChatMessage{{Role: "user", Content: userMessage}})
}

// StreamChatFromMessages 送多則訊息給 Ollama，串流回傳助理回覆。
func (o *OllamaChat) StreamChatFromMessages(ctx context.Context, messages []ChatMessage) (<-chan string, <-chan error) {
	chunks := make(chan string)
	errCh := make(chan error, 1)

	go func() {
		defer close(chunks)
		defer close(errCh)

		body, err := json.Marshal(ollamaChatReq{
			Model:    o.model,
			Messages: messages,
			Stream:   true,
		})
		if err != nil {
			errCh <- fmt.Errorf("chat request marshal: %w", err)
			return
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/api/chat", bytes.NewReader(body))
		if err != nil {
			errCh <- fmt.Errorf("chat request: %w", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := o.client.Do(req)
		if err != nil {
			errCh <- fmt.Errorf("chat http: %w", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			log.Printf("[ollama_chat] chat api error status=%d body=%s", resp.StatusCode, string(body))
			errCh <- fmt.Errorf("chat api status: %d body: %s", resp.StatusCode, string(body))
			return
		}

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			var parsed ollamaChatRespLine
			if err := json.Unmarshal([]byte(line), &parsed); err != nil {
				continue
			}
			if parsed.Error != "" {
				errCh <- fmt.Errorf("%s", parsed.Error)
				return
			}
			if parsed.Done {
				return
			}
			if parsed.Message != nil && parsed.Message.Content != "" {
				select {
				case chunks <- parsed.Message.Content:
				case <-ctx.Done():
					errCh <- ctx.Err()
					return
				}
			}
		}
		if err := scanner.Err(); err != nil {
			errCh <- fmt.Errorf("chat read: %w", err)
		}
	}()

	return chunks, errCh
}

// ChatWithTools 送 messages 與 tools；若 LLM 回傳 tool_calls 則回傳第一個 ToolCallRequest 且 content 為空；否則回傳助理 content。
func (o *OllamaChat) ChatWithTools(ctx context.Context, messages []ChatMessage, tools []ToolDef) (*ToolCallRequest, string, error) {
	body, err := json.Marshal(ollamaChatReq{
		Model:    o.model,
		Messages: messages,
		Stream:   true,
		Tools:    tools,
	})
	if err != nil {
		return nil, "", fmt.Errorf("chat request marshal: %w", err)
	}

	fmt.Println("[ollama_chat] api = ", o.baseURL+"/api/chat")
	fmt.Println("[ollama_chat] body = ", string(body))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return nil, "", fmt.Errorf("chat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.client.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("chat http: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("[ollama_chat] chat api error status=%d body=%s", resp.StatusCode, string(body))
		return nil, "", fmt.Errorf("chat api status: %d body: %s", resp.StatusCode, string(body))
	}

	var contentBuf strings.Builder
	var accumulatedToolCalls []struct {
		ID        string
		Name      string
		Arguments strings.Builder
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var parsed ollamaChatRespLine
		if err := json.Unmarshal([]byte(line), &parsed); err != nil {
			continue
		}
		if parsed.Error != "" {
			return nil, "", fmt.Errorf("%s", parsed.Error)
		}
		if parsed.Message != nil {
			if parsed.Message.Content != "" {
				contentBuf.WriteString(parsed.Message.Content)
			}
			for i, tc := range parsed.Message.ToolCalls {
				if tc.Function == nil {
					continue
				}
				for len(accumulatedToolCalls) <= i {
					accumulatedToolCalls = append(accumulatedToolCalls, struct {
						ID        string
						Name      string
						Arguments strings.Builder
					}{})
				}
				if tc.ID != "" {
					accumulatedToolCalls[i].ID = tc.ID
				}
				if tc.Function.Name != "" {
					accumulatedToolCalls[i].Name = tc.Function.Name
				}
				if tc.Function.Arguments != "" {
					accumulatedToolCalls[i].Arguments.WriteString(tc.Function.Arguments)
				}
			}
		}
		if parsed.Done {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, "", fmt.Errorf("chat read: %w", err)
	}

	if len(accumulatedToolCalls) > 0 && accumulatedToolCalls[0].Name != "" {
		tc := &ToolCallRequest{
			ID:        accumulatedToolCalls[0].ID,
			Name:      accumulatedToolCalls[0].Name,
			Arguments: accumulatedToolCalls[0].Arguments.String(),
		}
		return tc, "", nil
	}
	return nil, contentBuf.String(), nil
}
