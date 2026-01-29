package events

import (
	"sync"
)

// PageEvent 單頁完成時推送的資料（不含 URL，由 handler 依 request 組裝）。
type PageEvent struct {
	Page      int    `json:"page"`
	ImagePath string `json:"-"`
	TextPath  string `json:"-"`
	Text      string `json:"text"`
}

// DoneEvent 全部頁面處理完成。
type DoneEvent struct{}

// JobEvent 為 PageEvent 或 DoneEvent 的封裝，供 channel 傳遞。
type JobEvent struct {
	Page *PageEvent
	Done bool
}

// Registry 依 pdf_id 訂閱／發布 job 進度事件。
type Registry struct {
	mu     sync.RWMutex
	subs   map[string]map[chan<- JobEvent]struct{}
	closed map[string]bool
}

func NewRegistry() *Registry {
	return &Registry{
		subs:   make(map[string]map[chan<- JobEvent]struct{}),
		closed: make(map[string]bool),
	}
}

// Subscribe 訂閱 pdfID 的進度；回傳的 channel 會收到 PageEvent 與 DoneEvent，Done 後會 close。
// cancel 用來提早取消訂閱。
func (r *Registry) Subscribe(pdfID string) (ch <-chan JobEvent, cancel func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.subs[pdfID] == nil {
		r.subs[pdfID] = make(map[chan<- JobEvent]struct{})
	}
	c := make(chan JobEvent, 8)
	r.subs[pdfID][c] = struct{}{}
	cancel = func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if m, ok := r.subs[pdfID]; ok {
			delete(m, c)
			close(c)
			if len(m) == 0 {
				delete(r.subs, pdfID)
			}
		}
	}
	return c, cancel
}

// Publish 對訂閱 pdfID 的 channel 發送事件；若 event 為 Done，會關閉所有該 pdfID 的 channel 並清空訂閱。
func (r *Registry) Publish(pdfID string, event JobEvent) {
	r.mu.Lock()
	m := r.subs[pdfID]
	if m == nil {
		r.mu.Unlock()
		return
	}
	chans := make([]chan<- JobEvent, 0, len(m))
	for ch := range m {
		chans = append(chans, ch)
	}
	if event.Done {
		delete(r.subs, pdfID)
	}
	r.mu.Unlock()

	for _, ch := range chans {
		ch <- event
		if event.Done {
			close(ch)
		}
	}
}
