package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/embedder"
	"pdf_parser/api/internal/llm"
	"pdf_parser/api/internal/middleware"
	"pdf_parser/api/internal/repo"
)

const maxMessageLen = 4096
const maxToolResultLen = 6000
const searchSimilarLimit = 5

const searchPDFToolName = "search_pdf_content"

// chatReq POST /api/v1/chat 的 request body。
type chatReq struct {
	Message string `json:"message"`
}

// toolCallArgs 解析 search_pdf_content 的 arguments JSON。
type toolCallArgs struct {
	Query string `json:"query"`
}

// Chat 處理 POST /api/v1/chat：驗證 body、可選 RAG（LLM 決定是否查向量庫）、將 delta 寫成 SSE。
func Chat(streamer llm.ChatStreamer, cfg *config.Config, emb embedder.Embedder, embRepo repo.EmbeddingRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		if streamer == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "chat not configured"})
			return
		}

		var body chatReq
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid body"})
			return
		}
		if body.Message == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "message is required"})
			return
		}
		if len(body.Message) > maxMessageLen {
			c.JSON(http.StatusBadRequest, gin.H{"error": "message too long"})
			return
		}

		userIDVal, exists := c.Get(middleware.UserIDKey)
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		userID, ok := userIDVal.(uint)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "invalid user context"})
			return
		}

		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("X-Accel-Buffering", "no")
		c.Status(http.StatusOK)
		c.Writer.Flush()

		ctx := c.Request.Context()

		if emb != nil && embRepo != nil {
			// 原流程：由 LLM 決定是否呼叫 search_pdf_content（註解保留以便還原）
			// if withTools, ok := streamer.(llm.ChatStreamerWithTools); ok {
			// 	tools := []llm.ToolDef{{
			// 		Type: "function",
			// 		Function: llm.ToolFunction{
			// 			Name:        searchPDFToolName,
			// 			Description: "搜尋當前使用者的 PDF 頁面內容，適合回答某段文字出現在哪個 PDF、或根據 PDF 內容回答問題。",
			// 			Parameters: map[string]interface{}{
			// 				"type": "object",
			// 				"properties": map[string]interface{}{
			// 					"query": map[string]string{"type": "string", "description": "搜尋或問題描述"},
			// 				},
			// 				"required": []string{"query"},
			// 			},
			// 		},
			// 	}}
			// 	toolCall, content, err := withTools.ChatWithTools(ctx, []llm.ChatMessage{{Role: "user", Content: body.Message}}, tools)
			// 	if err != nil {
			// 		writeSSEError(c, err.Error())
			// 		return
			// 	}
			// 	if toolCall != nil && toolCall.Name == searchPDFToolName {
			// 		toolResult := runSearchPDF(ctx, cfg, emb, embRepo, userID, toolCall, body.Message)
			// 		if len(toolResult) > maxToolResultLen {
			// 			toolResult = toolResult[:maxToolResultLen] + "\n...(已截斷)"
			// 		}
			// 		writeSSEStatus(c, "正在查詢 PDF…")
			// 		messages := []llm.ChatMessage{
			// 			{Role: "user", Content: body.Message},
			// 			{Role: "assistant", Content: "", ToolCalls: []llm.ToolCallRequest{*toolCall}},
			// 			{Role: "tool", Content: toolResult, ToolCallID: toolCall.ID},
			// 		}
			// 		chunks, errCh := streamer.StreamChatFromMessages(ctx, messages)
			// 		streamToSSE(c, chunks, errCh)
			// 		return
			// 	}
			// 	if content != "" {
			// 		writeSSEChunk(c, content)
			// 		writeSSEDone(c)
			// 		return
			// 	}
			// }

			// 直接向量搜尋：一律先查向量庫，再以結果送 LLM 串流回覆
			argsBytes, _ := json.Marshal(toolCallArgs{Query: body.Message})
			syntheticToolCall := &llm.ToolCallRequest{
				ID:        "direct-search",
				Name:      searchPDFToolName,
				Arguments: string(argsBytes),
			}
			toolResult := runSearchPDF(ctx, cfg, emb, embRepo, userID, syntheticToolCall, body.Message)
			if len(toolResult) > maxToolResultLen {
				toolResult = toolResult[:maxToolResultLen] + "\n...(已截斷)"
			}
			fmt.Println("[handlers] toolResult = ", toolResult)
			writeSSEStatus(c, "正在查詢 PDF…")
			messages := []llm.ChatMessage{
				{Role: "system", Content: "請一律使用繁體中文回覆。"},
				{Role: "user", Content: body.Message},
				{Role: "assistant", Content: "", ToolCalls: []llm.ToolCallRequest{*syntheticToolCall}},
				{Role: "tool", Content: toolResult, ToolCallID: syntheticToolCall.ID},
			}
			chunks, errCh := streamer.StreamChatFromMessages(ctx, messages)
			streamToSSE(c, chunks, errCh)
			return
		}

		chunks, errCh := streamer.StreamChat(ctx, body.Message)
		streamToSSE(c, chunks, errCh)
	}
}

func runSearchPDF(ctx context.Context, cfg *config.Config, emb embedder.Embedder, embRepo repo.EmbeddingRepo, userID uint, toolCall *llm.ToolCallRequest, fallbackQuery string) string {
	query := fallbackQuery
	if toolCall.Arguments != "" {
		var args toolCallArgs
		if err := json.Unmarshal([]byte(toolCall.Arguments), &args); err == nil && args.Query != "" {
			query = args.Query
		}
	}
	vec, err := emb.Embed(ctx, query)
	if err != nil {
		log.Printf("chat embed: %v", err)
		return "查詢向量化失敗，請稍後再試。"
	}
	if len(vec) == 0 {
		return "無法取得查詢向量。"
	}
	results, err := embRepo.SearchSimilar(ctx, userID, vec, searchSimilarLimit)
	if err != nil {
		log.Printf("chat SearchSimilar: %v", err)
		return "搜尋 PDF 失敗，請稍後再試。"
	}
	if len(results) == 0 {
		return "未找到相關 PDF 內容。"
	}
	var b strings.Builder
	b.WriteString("以下為相關 PDF 內容：\n\n")
	for _, r := range results {
		text, err := readPageText(cfg.DataRoot, userID, r.PdfID, r.TextPath)
		if err != nil || text == "" {
			continue
		}
		b.WriteString("[PDF: ")
		b.WriteString(r.Filename)
		b.WriteString("] 第 ")
		b.WriteString(itoa(r.PageIndex))
		b.WriteString(" 頁：\n")
		b.WriteString(text)
		b.WriteString("\n\n")
	}
	return b.String()
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b [12]byte
	p := len(b) - 1
	for i > 0 {
		b[p] = byte('0' + i%10)
		i /= 10
		p--
	}
	return string(b[p+1:])
}

func writeSSEChunk(c *gin.Context, content string) {
	if content == "" {
		return
	}
	data, _ := json.Marshal(map[string]string{"content": content})
	_, _ = c.Writer.WriteString("event: chunk\ndata: " + string(data) + "\n\n")
	c.Writer.Flush()
}

func writeSSEDone(c *gin.Context) {
	_, _ = c.Writer.WriteString("event: done\ndata: {}\n\n")
	c.Writer.Flush()
}

func writeSSEError(c *gin.Context, msg string) {
	data, _ := json.Marshal(map[string]string{"error": msg})
	_, _ = c.Writer.WriteString("event: error\ndata: " + string(data) + "\n\n")
	c.Writer.Flush()
}

func writeSSEStatus(c *gin.Context, msg string) {
	data, _ := json.Marshal(map[string]string{"message": msg})
	_, _ = c.Writer.WriteString("event: status\ndata: " + string(data) + "\n\n")
	c.Writer.Flush()
}

func streamToSSE(c *gin.Context, chunks <-chan string, errCh <-chan error) {
	for {
		select {
		case chunk, ok := <-chunks:
			if !ok {
				writeSSEDone(c)
				return
			}
			writeSSEChunk(c, chunk)
		case err, ok := <-errCh:
			if ok && err != nil {
				writeSSEError(c, err.Error())
			}
			return
		}
	}
}
