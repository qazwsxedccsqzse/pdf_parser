package embedder

import "context"

// Embedder 將文字轉成向量；若 text 為空可回傳 nil 或長度 0 的 slice。
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}
