# PDF Parser

後端 API（Go + Gin）提供 PDF 上傳、逐頁轉圖與圖→文解析；可選以 Python 腳本（pdf2image + OpenAI）執行轉圖與圖→文，並透過 Pipeline 與事件註冊將進度即時推送到前端（SSE）。

---

## Parser (Python) 環境

macOS 上以 Homebrew 安裝的 Python 屬於 **externally-managed-environment**（[PEP 668](https://peps.python.org/pep-0668/)），無法直接用 `pip3 install -r requirements.txt` 裝到系統，否則會出現：

```
error: externally-managed-environment
× This environment is externally managed
```

**作法：在專案內建立虛擬環境，在 venv 裡安裝依賴。**

```bash
cd parser
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
```

之後要執行 `parser.py` 或讓 Go 呼叫 Python 時，請用此虛擬環境的 Python，例如：

```bash
# 手動測試圖→文
source parser/.venv/bin/activate
python parser/parser.py image-to-text --image /path/to/page_1.png
```

若由 Go API 啟動 Python（`PARSER_SCRIPT_PATH` + 系統 `python3`），請將 `PARSER_PYTHON`（或對應設定）指向 venv 的直譯器，例如：`parser/.venv/bin/python`。

---

## Golang 呼叫 Python

API 透過 **Parser 介面**（`api/internal/parser/parser.go`）抽象 PDF 轉圖與圖→文；實作可為 **Stub**（測試用）或 **PythonParser**（呼叫 `parser/parser.py`）。

### 呼叫方式

- **PythonParser**（`api/internal/parser/python.go`）以 `os/exec` 啟動 **subprocess** 呼叫 `parser/parser.py`，不經 HTTP。
- 啟動時若設定 `PARSER_SCRIPT_PATH`（指向 `parser/parser.py` 絕對路徑），main 會使用 `parser.NewPython(cfg.ParserPython, abs)`；否則使用 `parser.NewStub()`。

### 兩類子命令

| 子命令 | 用途 | Go 呼叫方式 | Python 輸出 |
|--------|------|--------------|-------------|
| `pdf-to-images` | PDF 逐頁轉成 PNG | `PDFToImagesStream(pdfPath, outDir, onPage)` | **NDJSON**：每寫入一頁輸出一行 `{"page": N, "filename": "page_N.png"}`，結束輸出 `{"done": true}`；錯誤輸出 `{"error": "..."}` |
| `image-to-text` | 單張圖→文字（OpenAI 多模態） | `ImageToText(imagePath)` | 單行 JSON `{"text": "..."}`；錯誤時 `{"error": "..."}` |

### pdf-to-images 串流協定（NDJSON）

- Go 啟動：`exec.Command(pythonExec, scriptPath, "pdf-to-images", "--pdf", absPdf, "--out", absOut)`，並將 **stdout 接到 pipe**（`cmd.StdoutPipe()`）。
- Go 以 `bufio.Scanner` **逐行**讀取 stdout；每行 parse JSON：
  - `{"page": N, "filename": "page_N.png"}` → 組出 imagePath，呼叫 **onPage(N, imagePath)**。
  - `{"done": true}` → 結束讀取，`cmd.Wait()` 後 return。
  - `{"error": "..."}` → 回傳錯誤並 Kill process。
- Python（`parser/parser.py`）在 `pdf_to_images` 的 loop 中，每寫入一張圖後立刻 `print(json.dumps({"page": i, "filename": name}), flush=True)`，全部完成後 `print(json.dumps({"done": True}), flush=True)`，讓 Go 能「每收到一頁就處理一頁」，不需等整份 PDF 轉完。

### image-to-text

- Go 每次呼叫：`exec.Command(..., "image-to-text", "--image", absPath)`，`cmd.Run()` 後從 stdout 讀取單行 JSON，解析 `{"text": "..."}` 回傳給呼叫端。

---

## Golang 透過 Pipeline 讀取 Python 處理進度

處理進度由 **Pipeline** 驅動，並透過 **events.Registry** 推給訂閱者（例如 SSE handler）；Python 只負責「轉圖並輸出 NDJSON」，進度讀取與推送都在 Go 端完成。

### 流程概觀

```
上傳 PDF → 建立 pdf 紀錄 → goroutine 啟動 Pipeline.Process(pdfID)
                              ↓
         Pipeline 呼叫 parser.PDFToImagesStream(pdfPath, dir, onPage)
                              ↓
         Python 子行程：每寫一頁輸出一行 NDJSON
                              ↓
         Go 逐行讀取 → 每行呼叫 onPage(pageIndex, imagePath)
                              ↓
         onPage 內：ImageToText(imagePath) → 寫 page_N.txt → Create Page → Publish(PageEvent)
                              ↓
         Registry.Publish(pdfID, JobEvent{Page: ...}) → 所有訂閱該 pdfID 的 channel 收到
                              ↓
         SSE handler 已 Subscribe(pdfID)，收到後寫入 event: page / event: end 給前端
```

### 元件說明

1. **Pipeline**（`api/internal/pipeline/pipeline.go`）
   - `Process(pdfID)`：載入 pdf 紀錄與檔案路徑，設 `status=processing`，呼叫 **parser.PDFToImagesStream(pdfPath, dir, onPage)**。
   - **onPage callback** 內對「該頁」依序：`ImageToText(imagePath)`、寫入 `page_N.txt`、`pageRepo.Create(Page)`、若 `reg != nil` 則 **reg.Publish(pdfID, JobEvent{Page: PageEvent{...}})**。
   - `PDFToImagesStream` 回傳後：`reg.Publish(pdfID, JobEvent{Done: true})`、更新 `pdf.TotalPages` 與 `status=completed`。
   - 因此「每轉完一頁」Python 輸出一行 → Go 讀到一行 → onPage 執行 → Publish 一筆 PageEvent，前端即可即時收到。

2. **events.Registry**（`api/internal/events/progress.go`）
   - **Subscribe(pdfID)**：回傳 `<-chan JobEvent` 與 cancel；同一 pdfID 可有多個訂閱者（例如多個 SSE 連線）。
   - **Publish(pdfID, event)**：對該 pdfID 所有 channel 發送 event；若 event 為 `Done: true`，發完後關閉並清掉該 pdfID 的訂閱。
   - Pipeline 在 onPage 與結尾呼叫 Publish；SSE handler 在 `GET /jobs/:job_id/events`（或 `/pdfs/:pdf_id/events`）時 Subscribe(pdfID)，迴圈讀 channel 並寫成 SSE `event: page` / `event: end`。

3. **main 組裝**
   - `reg := events.NewRegistry()`；`pl := pipeline.New(...)`；**pl.SetRegistry(reg)**。
   - 上傳 handler 在建立 pdf 後 `go pl.Process(pdfID)`。
   - SSE 路由將 **reg** 傳給 `handlers.JobEventsSSE(pdfRepo, reg)`，handler 內對每個請求 `reg.Subscribe(job_id)` 並串流事件。

### 時序（單頁）

- Python 寫入 `page_1.png` → 輸出 `{"page":1,"filename":"page_1.png"}\n`。
- Go 讀到該行 → `onPage(1, imagePath)` → ImageToText → 寫 `page_1.txt` → Create Page → **Publish(pdfID, JobEvent{Page: ...})**。
- 訂閱中的 SSE 連線收到 JobEvent → 寫出 `event: page\ndata: {"page":1,"image_url":"...","text":"..."}\n\n`。
- 重複至最後一頁 → Python 輸出 `{"done":true}` → Go 結束讀取 → Publish(Done) → SSE 送出 `event: end` 並關閉。

---

## 執行後端單元測試

```bash
cd api && go clean -cache -testcache && GOOS=darwin GOARCH=arm64 go test ./...
```

若遇 exec format error 可加上 `GOOS=darwin GOARCH=arm64`；快取權限問題可加 `GOCACHE=$(pwd)/.cache`。
