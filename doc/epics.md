---
stepsCompleted: ["step-01-validate-prerequisites", "step-02-design-epics", "step-03-create-stories", "step-04-final-validation"]
inputDocuments: ["doc/prd.md", "doc/architecture.md"]
---

# pdf_parser - Epic Breakdown

## Overview

本文件將 PRD 與 Architecture 需求拆解為可實作的 Epics 與 Stories，供開發團隊執行。後端與前端相關 stories 另拆為 `doc/backend-execution.md` 與 `doc/frontend-execution.md` 以利分區執行。

## Requirements Inventory

### Functional Requirements

FR1: Web 登入／登出頁面：支援註冊與登入（username、email、密碼）；登入時若帳號為 inactive 則拒絕並回傳明確說明，不發放 JWT。
FR2: Web 登入後提供串流上傳 PDF 的頁面。
FR3: Web 即時進度：清楚呈現目前處理到 PDF 第幾頁，即時顯示該頁圖片與轉譯文字。
FR4: Web 透過 API 取得該用戶所有已轉換的 PDF，以列表呈現。
FR5: Web 點擊列表項目後顯示該 PDF 所有圖片及對應文字。
FR6: 註冊欄位 username、email、密碼；開放註冊；註冊後預設 state=2（inactive）；需管理員改 DB 為 state=1 後帳號才可正常使用。
FR7: Server 用戶註冊、登入、登出；依 JWT 與用戶 state 控制存取。
FR8: Server 上傳 API 支援串流上傳 PDF；檔案大小可配置；失敗時支援使用者重試。
FR9: Server 逐頁轉圖並解析每頁文字；以即時通道（SSE）通知目前第幾頁並回傳該頁圖片與解析內容。
FR10: Server 儲存：PDF／圖片／文字存本地檔案系統；解析結果寫入 DB 並產出文字檔；依 user_id 專屬目錄。
FR11: Server LLM：預設 OpenAI 多模態、可切換、支援本地模型；辨識中英文；不提供解析失敗僅較不精準。
FR12: 檔案永久保留；第一版不支援刪除、不限制配額。
FR13: CLI -i 指定 PDF 路徑、-o 指定輸出目錄（選填，預設 pdf_parse_output）、-t 指定 uid 離線簽發 JWT。
FR14: MCP 可傳入 JWT 驗證；工具 list_pdf 回傳 pdf id、檔名、頁數、所有圖片網址、所有文字檔案網址。

### NonFunctional Requirements

NFR1: 第一版以本地端運行為前提；效能盡量最佳化、記憶體使用少。
NFR2: 第一版不考慮高可用（單機即可）。
NFR3: 生產或對外環境傳輸使用 HTTPS；JWT 過期時間與簽發驗證邏輯明確定義；密鑰存放與輪替方式定義。

### Additional Requirements

- 即時進度採用 SSE（架構選型）；Go API 使用 net/http、ServeMux；PostgreSQL + GORM；解析服務與 MCP 使用 Python。
- 目錄結構：frontend/、api/、parser/、mcp_server/、cli/、scripts/、doc/；根目錄啟動腳本可參數指定 api|mcp|frontend|all。
- 環境變數：DATABASE_URL、JWT_SECRET、JWT_EXPIRE_HOURS、DATA_ROOT、MAX_FILE_SIZE_MB、OPENAI_API_KEY 等。
- 資料表概念：user（id, username, email, password_hash, state, created_at）、pdf（id, user_id, filename, total_pages, status, created_at）、page（id, pdf_id, page_index, image_path, text_path 等）。
- API：登入回傳 JWT；需權限 route 以 middleware 驗證 JWT 且 user.state==1；POST 串流上傳回傳 job_id/pdf_id；GET SSE 某 job 的 event stream；GET pdfs、GET pdfs/:id 回傳 list_pdf 對應結構。
- list_pdf 回傳格式：每筆 PDF 含 pdf id、檔名、頁數、圖片 URL 列表、文字檔 URL 列表（順序與頁序一致）。
- CLI 離線 JWT：讀取 JWT_SECRET，HS256 簽發 sub=uid，過期可配置。

### FR Coverage Map

FR1: Epic 1 - Web 登入登出與註冊流程
FR2: Epic 2 - Web 串流上傳頁面
FR3: Epic 2 - Web 即時進度呈現
FR4: Epic 3 - Web PDF 列表
FR5: Epic 3 - Web PDF 詳情
FR6: Epic 1 - 註冊與帳號狀態（inactive/active）
FR7: Epic 1 - Server 註冊／登入／登出與 JWT
FR8: Epic 2 - Server 串流上傳與可配置、重試
FR9: Epic 2 - Server 逐頁解析與 SSE
FR10: Epic 2 - Server 儲存與目錄結構
FR11: Epic 2 - Server LLM 整合（OpenAI 多模態）
FR12: Epic 2 - 儲存策略（永久、不刪除、不配額）
FR13: Epic 4 - CLI -i/-o/-t
FR14: Epic 5 - MCP JWT 與 list_pdf

## Epic List

### Epic 1: 用戶認證與帳號
用戶可註冊（username、email、密碼）、登入、登出；註冊後預設 inactive，需管理員改 DB 啟用後才可登入。Server 依 JWT 與 state 控制存取。
**FRs covered:** FR1, FR6, FR7

### Epic 2: PDF 上傳與即時解析
用戶可串流上傳 PDF，即時看到目前第幾頁與該頁圖片、轉譯文字（SSE）；Server 逐頁轉圖、呼叫 LLM 解析、寫入 DB 與本地檔案，依 user_id 目錄儲存。
**FRs covered:** FR2, FR3, FR8, FR9, FR10, FR11, FR12

### Epic 3: PDF 列表與詳情檢視
用戶可查看已轉換的 PDF 列表，並點擊進入詳情看到該 PDF 所有圖片與對應文字。
**FRs covered:** FR4, FR5

### Epic 4: CLI 工具
維運／本地可透過 CLI 以 -i 指定 PDF、-o 指定輸出目錄進行解析；-t 指定 uid 時離線簽發 JWT 並輸出。
**FRs covered:** FR13

### Epic 5: MCP Server 與 list_pdf
外部客戶端可持 JWT 呼叫 MCP 工具 list_pdf，取得該用戶所有 PDF 的 id、檔名、頁數、所有圖片網址、所有文字檔案網址。
**FRs covered:** FR14

---

## Epic 1: 用戶認證與帳號

用戶可註冊、登入、登出；註冊後預設 inactive，需管理員改 DB 啟用；Server 以 JWT 與 state 控制存取。

### Story 1.1: 後端—用戶資料表與註冊 API（Backend）

As a 未註冊用戶,
I want 以 username、email、密碼註冊,
So that 可經管理員啟用後登入使用服務。

**Acceptance Criteria:**

**Given** 專案已有 Go API 專案骨架與 PostgreSQL 連線（GORM）
**When** 呼叫 POST /api/v1/auth/register，body 含 username、email、password
**Then** 建立 user 紀錄（username、email、password_hash、state=2、created_at），回傳 201 與用戶 id（不回傳密碼）
**And** username、email 不可與既有用戶重複，否則 409；必填欄位缺漏則 400

### Story 1.2: 後端—登入與 JWT 簽發（Backend）

As a 已註冊且已啟用用戶,
I want 以 username/email 與密碼登入,
So that 取得 JWT 以存取需權限的 API。

**Acceptance Criteria:**

**Given** user 存在且 state=1（active）
**When** 呼叫 POST /api/v1/auth/login，body 含 username 或 email 與 password
**Then** 驗證密碼正確後以 JWT_SECRET 簽發 JWT（sub=user_id、過期可配置），回傳 200 與 { token }
**And** 若 user 不存在或密碼錯誤回傳 401；若 state=2（inactive）回傳 403 與明確說明（例如「帳號未啟用，請聯絡管理員」），不發放 JWT

### Story 1.3: 後端—登出與受保護 Route Middleware（Backend）

As a 已登入用戶,
I want 可登出並以 JWT 存取受保護 API,
So that 登出後 token 失效（若實作黑名單）且僅 active 用戶可呼叫需權限的 API。

**Acceptance Criteria:**

**Given** 已實作登入與 JWT 簽發
**When** 實作 POST /api/v1/auth/logout（可選：將 token 列入黑名單或僅前端丟棄）
**And** 需權限的 route 使用 middleware：驗證 Authorization Bearer JWT、解出 user_id、查 DB 確認 user.state==1
**Then** JWT 無效或過期回傳 401；state!=1 回傳 403；通過則放行至 handler

### Story 1.4: 前端—註冊與登入登出頁面（Frontend）

As a 用戶,
I want 在 Web 上註冊、登入、登出,
So that 可取得 JWT 並進入需登入的頁面。

**Acceptance Criteria:**

**Given** 前端為 React + Tailwind + shadcn，已有 API base URL 設定
**When** 用戶進入註冊頁，填寫 username、email、密碼並送出
**Then** 呼叫 POST /api/v1/auth/register，成功後顯示「註冊成功，請聯絡管理員啟用帳號」
**When** 用戶進入登入頁，填寫 username 或 email 與密碼並送出
**Then** 呼叫 POST /api/v1/auth/login，成功則儲存 token（如 localStorage）並導向首頁／上傳頁；403 顯示「帳號未啟用，請聯絡管理員」；401 顯示帳密錯誤
**And** 提供登出按鈕，登出時清除 token 並導向登入頁

---

## Epic 2: PDF 上傳與即時解析

用戶可串流上傳 PDF，即時看到目前第幾頁與該頁圖片、轉譯文字；Server 逐頁轉圖、LLM 解析、寫 DB 與本地檔案。

### Story 2.1: 後端—串流上傳 API 與儲存目錄（Backend）

As a 已登入用戶,
I want 以串流方式上傳 PDF,
So that 不需先將整檔載入記憶體即可開始處理。

**Acceptance Criteria:**

**Given** 用戶已通過 JWT middleware，且 DATA_ROOT 已配置
**When** 呼叫 POST /api/v1/pdfs/upload（body 為 PDF 二進位串流或 multipart）
**Then** 在 {DATA_ROOT}/{user_id}/{pdf_id}/ 建立目錄（pdf_id 由 API 產生），將 PDF 寫入該目錄（如 original.pdf）
**And** 建立 pdf 紀錄（user_id、filename、total_pages 待解析後更新、status=pending），回傳 202 與 { pdf_id, job_id }（或同一 id）；若設定 MAX_FILE_SIZE_MB 則超過回傳 413；支援使用者重試（同一檔案可再次上傳新建 job）

### Story 2.2: 後端—逐頁轉圖與解析服務整合（Backend）

As a 系統,
I want 將 PDF 逐頁轉成圖片並呼叫解析服務取得每頁文字,
So that 每完成一頁即可寫入 DB 與檔案並供 SSE 推送。

**Acceptance Criteria:**

**Given** 已存在上傳後的 PDF 檔案與 pdf 紀錄
**When** 背景或同步流程依架構選定方式（Go 內建 pdf 庫或呼叫 Python parser）逐頁轉圖，每頁存為 {DATA_ROOT}/{user_id}/{pdf_id}/page_{N}.png
**Then** 每頁轉完後呼叫圖→文服務（Python OpenAI 多模態），取得文字後寫入 {pdf_id}/page_{N}.txt 與 DB page 紀錄（pdf_id、page_index、image_path、text_path）；不標「解析失敗」，僅結果較不精準
**And** 更新 pdf 的 total_pages、status；串流上傳與逐頁處理盡量控制記憶體使用（NFR1）

### Story 2.3: 後端—SSE 即時進度與檔案 URL（Backend）

As a 已登入用戶,
I want 訂閱上傳任務的即時進度,
So that 即時看到目前第幾頁與該頁圖片、文字。

**Acceptance Criteria:**

**Given** 已有 job_id 或 pdf_id 對應的處理流程
**When** 用戶呼叫 GET /api/v1/jobs/{job_id}/events（或 GET /api/v1/pdfs/{pdf_id}/events），且帶有效 JWT、為該 pdf 的擁有者
**Then** 回傳 SSE stream；每完成一頁推送一筆 event（如 { page, image_url, text }），image_url 為可存取該圖的 API URL（如 /api/v1/files/...）；全部完成後送結束 event 並 close
**And** 提供 GET /api/v1/files/:user_id/:pdf_id/:filename 或等同 route 供前端與 list_pdf 取得圖片／文字檔（需驗證 JWT 與擁有權）

### Story 2.4: 前端—串流上傳與即時進度頁（Frontend）

As a 已登入用戶,
I want 選擇 PDF 上傳並即時看到目前第幾頁與該頁圖片、文字,
So that 體驗順暢、清楚知道處理進度。

**Acceptance Criteria:**

**Given** 已實作上傳 API 與 SSE endpoint
**When** 用戶在「上傳」頁選擇 PDF 並送出
**Then** 以 POST 串流或 multipart 上傳，取得 pdf_id/job_id 後訂閱 GET .../events 的 SSE
**When** 每收到一筆 SSE 事件
**Then** 更新 UI：目前第 N 頁、總頁數、該頁圖片、該頁轉譯文字；進度條或步驟清楚可見（PRD：清楚知道目前處理到第幾頁）
**And** 收畢或錯誤時結束 SSE 並顯示完成或錯誤訊息；支援使用者重試（再次選擇同一檔案上傳）

---

## Epic 3: PDF 列表與詳情檢視

用戶可查看已轉換的 PDF 列表，並點擊進入詳情看到該 PDF 所有圖片與對應文字。

### Story 3.1: 後端—PDF 列表與詳情 API（Backend）

As a 已登入用戶,
I want 取得我的 PDF 列表與單一 PDF 詳情（含各頁圖片與文字 URL）,
So that 前端可顯示列表並進入詳情頁。

**Acceptance Criteria:**

**Given** 用戶已通過 JWT middleware
**When** 呼叫 GET /api/v1/pdfs
**Then** 回傳該 user_id 下所有 pdf 列表，每筆含 id、filename、total_pages、created_at（及可選 status）
**When** 呼叫 GET /api/v1/pdfs/:id，且 id 屬於該用戶
**Then** 回傳該 PDF 的 id、filename、total_pages、各頁 image_url 列表、各頁 text_url 列表（順序與頁序一致），與 PRD/架構 list_pdf 格式對齊

### Story 3.2: 前端—PDF 列表與詳情頁（Frontend）

As a 已登入用戶,
I want 看到我所有已轉換的 PDF 列表，並點擊進入詳情看每頁圖片與文字,
So that 可檢視過往上傳結果。

**Acceptance Criteria:**

**Given** 已實作 GET /api/v1/pdfs 與 GET /api/v1/pdfs/:id
**When** 用戶進入「PDF 列表」頁
**Then** 呼叫 GET /api/v1/pdfs，以列表呈現（檔名、頁數、建立時間等）；點擊一筆則導向該 PDF 詳情頁
**When** 用戶在詳情頁
**Then** 呼叫 GET /api/v1/pdfs/:id，顯示該 PDF 所有頁的圖片與對應文字（依頁序）；使用 shadcn 與 UI UX Pro Max 指引

---

## Epic 4: CLI 工具

維運／本地可透過 CLI 以 -i 指定 PDF、-o 指定輸出目錄；-t 指定 uid 時離線簽發 JWT。

### Story 4.1: CLI -i / -o 解析 PDF 並輸出（Backend）

As a 維運或本地用戶,
I want 以 CLI 指定 -i PDF 路徑與 -o 輸出目錄（選填）,
So that 在本機產出逐頁圖片與文字檔至指定目錄。

**Acceptance Criteria:**

**Given** CLI 可執行（Go 或 Python 實作）
**When** 執行 cli -i /path/to/file.pdf
**Then** 預設輸出目錄為當前目錄下 pdf_parse_output；若目錄不存在則建立
**When** 執行 cli -i /path/to/file.pdf -o /path/to/out
**Then** 輸出目錄為 /path/to/out；若不存在則建立
**And** 依架構將 PDF 逐頁轉圖並呼叫圖→文服務，產出 page_001.png、page_001.txt 等至輸出目錄（或依實作命名）

### Story 4.2: CLI -t 離線簽發 JWT（Backend）

As a 維運或本地用戶,
I want 以 -t uid 取得可用的 JWT,
So that 不需經由登入 API 即可取得 token 供 MCP 或手動呼叫 API 使用。

**Acceptance Criteria:**

**Given** CLI 可讀取 JWT_SECRET（環境變數或設定檔）
**When** 執行 cli -t {user_uid}
**Then** 以 HS256 簽發 JWT（sub=uid、過期時間可配置），將 token 輸出至 stdout 或指定檔案
**And** 不呼叫後端 API；密鑰與後端一致或使用獨立 CLI 用 secret（文件說明用途）

---

## Epic 5: MCP Server 與 list_pdf

外部客戶端可持 JWT 呼叫 list_pdf，取得該用戶所有 PDF 的 id、檔名、頁數、圖片與文字檔 URL。

### Story 5.1: MCP Server—JWT 驗證與 list_pdf 工具（Backend）

As a MCP 客戶端（如 AI 助理）,
I want 傳入用戶 JWT 後呼叫 list_pdf 工具,
So that 取得該用戶所有 PDF 的 id、檔名、頁數、所有圖片網址、所有文字檔案網址。

**Acceptance Criteria:**

**Given** MCP Server（Python）已啟動，可讀取 JWT_SECRET（與 API 一致）
**When** 客戶端連線時傳入 JWT（依 MCP 協定）
**Then** 驗證 JWT 有效且未過期，解出 user_id
**When** 客戶端呼叫 list_pdf 工具
**Then** 回傳該 user_id 下所有 PDF，每筆含：pdf id、檔名、頁數、所有圖片網址列表、所有文字檔案網址列表（順序與頁序一致）；URL 可為 API 的 file serving route 或 MCP 可解析的基底 URL
**And** JWT 無效或過期則拒絕工具呼叫

---

*Epics 與 Stories 完成；後端／前端分開執行清單見 doc/backend-execution.md、doc/frontend-execution.md。*
