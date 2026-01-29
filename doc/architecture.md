# 架構文件（Architecture）：PDF 轉圖片與內容解析服務

## 1. 文件目的與範圍

- **目的**：定義第一版 **MVP** 的技術選型、系統邊界與元件職責，供實作與維運對齊。
- **原則**：先求可跑、流程順暢、記憶體與效能可控；不預先做高可用、分散式或多機部署。
- **對齊**：本文件依 [PRD](prd.md) 撰寫，若有衝突以 PRD 為準。

---

## 2. MVP 範圍

### 2.1 納入 MVP
- Web：註冊／登入／登出、串流上傳 PDF、即時進度（目前第幾頁）、PDF 列表、PDF 詳情（圖＋文）。
- API：認證、串流上傳、逐頁轉圖＋解析、即時回傳該頁圖片與文字、本地檔案與 DB 寫入。
- 儲存：依用戶 ID 目錄、PDF／圖片／文字檔存本地；中繼資料與內容摘要存 PostgreSQL。
- CLI：`-i` PDF、`-o` 輸出目錄、`-t` uid 離線簽發 JWT。
- MCP：JWT 驗證、`list_pdf`（pdf id、檔名、頁數、所有圖片網址、所有文字檔案網址）。

### 2.2 刻意不納入 MVP（延後）
- 用戶刪除 PDF、儲存配額、排程清除。
- 高可用、多機、負載平衡。
- 多 LLM 切換 UI、本地模型整合（預留介面與設定即可）。

---

## 3. 技術選型

### 3.1 總覽

| 層級 | 選型 | 理由（MVP 導向） |
|------|------|------------------|
| 前端 | React 18+、Tailwind、shadcn/ui | PRD 指定；shadcn 與 Tailwind 搭配成熟，利於快速 UI。 |
| API 服務 | Go 1.22+、**Gin** | PRD 指定 Go；實作採用 Gin（路由、middleware、JSON 綁定）。 |
| 資料庫 | PostgreSQL、GORM | PRD 指定；關聯式足夠描述 user、pdf、page。 |
| 即時進度 | **SSE（Server-Sent Events）** | 單向、實作簡單、瀏覽器原生支援；MVP 不需雙向，避免 WebSocket 連線管理。 |
| PDF→圖 | 依實作語言：Go 用 `pdfcpu` 或 `unidoc`；或 Python `pdf2image` | 選一即可，以「逐頁、低記憶體」為優先。 |
| 圖→文（LLM） | **OpenAI 多模態 API**（如 gpt-4o 視覺） | PRD 預設；中英文辨識成熟；介面預留以便之後換本地模型。 |
| LLM／MCP 執行環境 | **Python** | PRD 指定；OpenAI SDK、MCP 生態以 Python 為主。 |
| 檔案儲存 | **本地檔案系統** | PRD 指定；無需 S3／雲端，降低複雜度。 |
| JWT | 單一密鑰（HS256）、過期時間可配置 | 簡單；CLI 離線簽發與後端共用同一 secret（或獨立 secret 僅 CLI 用）。 |

### 3.2 即時進度：為何選 SSE
- **需求**：伺服器主動推送「目前第 N 頁」＋該頁圖片與文字給前端。
- **SSE**：單向、HTTP 長連線、自動重連、實作與除錯簡單；MVP 不需前端推訊息回伺服器。
- **WebSocket**：可留作日後若需雙向即時互動再引入。

### 3.3 PDF 轉圖與解析流程（MVP）
1. API 以**串流**接收 PDF，寫入該用戶目錄暫存檔（或邊收邊轉頁，視選用函式庫而定）。
2. **逐頁**：每頁轉成一張圖片，寫入用戶目錄；呼叫 **Python 解析服務**（或同進程子流程）傳圖片，取得文字。
3. 每完成一頁：更新 DB、寫入文字檔、經 **SSE** 推一筆事件（頁號、圖片 URL、文字）給前端。
4. 全部分析完成：SSE 送結束事件；前端可關閉或維持連線至列表更新。

### 3.4 LLM 與多模型（MVP 邊界）
- **MVP**：僅實作 **OpenAI 多模態**（例如 gpt-4o），可辨識圖片中英文；不暴露「解析失敗」，僅「結果較不精準」。
- **擴充預留**：模型類型與 API 金鑰由**設定檔或環境變數**讀取，介面抽象成「送圖 → 回傳文字」，以便日後接本地／on-prem 模型。

---

## 4. 系統架構

### 4.1 元件與邊界（MVP）

```
                    ┌─────────────────────────────────────────────────────────┐
                    │                      使用者                               │
                    └─────────────────────────────────────────────────────────┘
                         │                    │                    │
                    Browser (SPA)          CLI (-i -o -t)      MCP Client (list_pdf)
                         │                    │                    │
                         ▼                    │                    ▼
                    ┌─────────┐               │              ┌─────────────┐
                    │  Frontend │              │              │  MCP Server  │
                    │ React /   │              │              │  (Python)    │
                    │ Tailwind │              │              │  JWT 驗證    │
                    │ shadcn   │              │              │  list_pdf    │
                    └────┬─────┘              │              └──────┬──────┘
                         │ HTTP/SSE            │                     │
                         ▼                    │                     │
                    ┌─────────────────────────┴─────────────────────▼────────┐
                    │                  API Server (Go)                         │
                    │  註冊/登入/登出 │ 串流上傳 │ SSE 進度 │ PDF 列表/詳情     │
                    │  JWT 驗證 │ 呼叫解析 Pipeline                             │
                    └────┬──────────────────────────────────┬─────────────────┘
                         │                                  │
           ┌─────────────┼─────────────┐                     │ 本機呼叫
           ▼             ▼             ▼                     ▼
    ┌────────────┐ ┌──────────┐ ┌─────────────┐     ┌─────────────────┐
    │ PostgreSQL │ │ 本地檔案  │ │ 設定/環境   │     │ 解析服務        │
    │ (GORM)     │ │ 依 uid/   │ │ JWT secret  │     │ (Python)        │
    │ user, pdf, │ │ pdf_id/   │ │ 檔案上限等  │     │ PDF→圖 或 圖→文 │
    │ page 等    │ │ 存 pdf,   │ └─────────────┘     │ (OpenAI 多模態) │
    └────────────┘ │ 圖, 文   │                      └─────────────────┘
                   └──────────┘
```

- **Frontend**：單一 SPA，呼叫 API 登入、上傳、訂閱 SSE、取得列表與詳情。
- **API Server (Go)**：所有 HTTP／SSE、認證、串流上傳、寫 DB 與檔案、協調「PDF→圖→文」流程。
- **解析服務 (Python)**：負責「圖→文」呼叫 OpenAI；若 PDF 轉圖也在 Python 做，則「PDF→圖」一併放此，由 Go 以指令或本機 HTTP 呼叫。
- **MCP Server (Python)**：獨立行程，驗證 JWT、讀取 DB 或檔案清單，實作 `list_pdf`。
- **CLI**：獨立二進位，`-i`/`-o` 可自包含 PDF 轉圖＋圖→文（本機）或呼叫 API；`-t` 僅用本地密鑰簽發 JWT，不經 API。

### 4.2 目錄結構（建議）

```
pdf_parser/
├── frontend/          # React + Tailwind + shadcn
├── api/               # Go API（GORM、SSE、上傳、路由）
├── parser/            # Python：PDF→圖、圖→文（OpenAI）、可被 api 或 CLI 呼叫
├── mcp_server/        # Python MCP，list_pdf + JWT
├── cli/               # Go 或 Python CLI（-i -o -t）
├── doc/               # prd.md, architecture.md, spec.md
├── scripts/           # 啟動腳本：start.sh / start.sh api|mcp|frontend|all
└── .env.example       # 環境變數範例（DB、JWT secret、OpenAI API key）
```

- 根目錄啟動腳本可帶參數只開 `api`、`mcp`、`frontend` 或全部，以利本地開發與除錯。

### 4.3 資料流：上傳到即時進度（MVP）

1. 前端：POST 上傳（multipart 或 body 串流）＋ 取得 SSE endpoint（例如 `GET /api/v1/jobs/{job_id}/events`）。
2. API：建立 job/pdf 紀錄、串流寫入暫存或直接逐頁處理；每頁完成 → 寫 DB、寫文字檔、SSE 推送 `{ page, image_url, text }`。
3. 前端：SSE 收一筆就更新 UI（當前頁、圖片、文字）；收畢或錯誤則結束。
4. 列表／詳情：既有 REST（如 `GET /api/v1/pdfs`、`GET /api/v1/pdfs/:id`）回傳 pdf id、檔名、頁數、圖片與文字檔 URL 列表。

### 4.4 儲存佈局（本地檔案）

- 基底目錄可配置（例如 `DATA_ROOT`）。
- 每用戶：`{DATA_ROOT}/{user_id}/`
  - 每支 PDF：`{user_id}/{pdf_id}/` 下放 `original.pdf`、`page_001.png` …、`page_001.txt` …（或單一 `content.txt` 依實作決定，PRD 允許每頁一檔或每 PDF 一檔）。
- 圖片／文字檔的「網址」：MVP 可用 API 提供靜態檔或專用 route（如 `GET /api/v1/files/:user_id/:pdf_id/:filename`）回傳檔案，前端與 list_pdf 回傳的 URL 即指向此類 endpoint。

### 4.5 資料庫（MVP 必要欄位概念）

- **user**：id, username, email, password_hash, state (1=active, 2=inactive), created_at 等。
- **pdf**：id, user_id, filename, total_pages, status, created_at 等。
- **page**：id, pdf_id, page_index, image_path, text_path, raw_text（可選），方便 list_pdf 與詳情組 URL。

具體 schema 由實作階段定案；GORM 以 migration 或 AutoMigrate 管理。

---

## 5. 介面與協定

### 5.1 API（Go）— 要點
- **認證**：登入回傳 JWT；需權限的 route 用 middleware 驗證 JWT 並檢查 user.state == 1。
- **上傳**：POST 串流接 PDF，回傳 job_id 或 pdf_id；前端用此訂閱 SSE。
- **SSE**：GET 某 job/pdf 的 event stream；每頁一筆 event，含 page、image_url、text；最後 close。
- **列表／詳情**：GET pdfs、GET pdfs/:id；回傳結構需能對應 PRD 的 list_pdf（id、檔名、頁數、圖片 URL 列表、文字檔 URL 列表）。

### 5.2 MCP list_pdf 回傳格式（對齊 PRD）
每筆 PDF 一筆紀錄：**pdf id**、**檔名**、**頁數**、**所有圖片網址**（順序與頁序一致）、**所有文字檔案網址**（順序與頁序一致）。URL 可為 API 的 file serving route。

### 5.3 CLI 離線 JWT（-t uid）
- CLI 讀取與後端**相同或獨立**的 JWT secret（環境變數或設定檔）；以 HS256 簽發 sub=uid、過期時間可配置的 token，輸出至 stdout 或檔案，供 MCP 或手動呼叫 API 使用。

---

## 6. 啟動順序與環境變數（MVP）

### 6.1 建議啟動順序
1. PostgreSQL 已運行。
2. 設定好 `.env`（或等同設定）。
3. API（Go）、Parser（若為獨立行程則先起）、Frontend（dev 或 build 後 serve）。
4. MCP 可獨立起，供 AI 助理等連線。

### 6.2 環境變數範例（必備）
- **API / 後端**：`DATABASE_URL`、`JWT_SECRET`、`JWT_EXPIRE_HOURS`、`DATA_ROOT`、`MAX_FILE_SIZE_MB`（可選，0 表示不限制）。
- **Parser**：`OPENAI_API_KEY`、可選 `OPENAI_MODEL`（如 gpt-4o）。
- **MCP**：`JWT_SECRET`（與 API 一致以便驗證）、可選 `API_BASE_URL`（若 MCP 需呼叫 API 取 list）。
- **CLI**：`JWT_SECRET`（離線簽發用）、可選 `DATA_ROOT`。

---

## 7. 安全與 NFR（MVP 最低）

- **傳輸**：本地開發可用 HTTP；對外或生產建議 **HTTPS**。
- **密鑰**：JWT_SECRET 不進版控；CLI 離線簽發若用獨立 secret，僅限維運使用。
- **效能／資源**：串流上傳與逐頁處理，避免整份 PDF 與全部圖片同時進記憶體；Parser 呼叫 OpenAI 可設 timeout 與重試（例如指數退避），不標「失敗」僅「不精準」。
- **高可用**：MVP 不考慮；單機、單 DB、單檔案儲存即可。

---

## 8. 版本與對齊

- **架構版本**：1.0（MVP）。
- **對齊**：PRD 1.1；若 PRD 增修，本文件需同步檢視。
- **後續可選**：WebSocket 取代 SSE（若需雙向）、多 LLM/本地模型切換、排程清除、刪除與配額。

---

*本文件為 MVP 架構，著重可實作與可維運，避免過度設計。*
