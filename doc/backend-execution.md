# 後端執行清單（Backend Execution）

本文件依 [epics.md](epics.md) 抽出**後端相關 Stories**，按建議執行順序排列，供後端開發使用。對應架構見 [architecture.md](architecture.md)。

---

## 執行順序總覽

| 順序 | Epic | Story | 標題 |
|------|------|-------|------|
| 1 | 1 | 1.1 | 後端—用戶資料表與註冊 API |
| 2 | 1 | 1.2 | 後端—登入與 JWT 簽發 |
| 3 | 1 | 1.3 | 後端—登出與受保護 Route Middleware |
| 4 | 2 | 2.1 | 後端—串流上傳 API 與儲存目錄 |
| 5 | 2 | 2.2 | 後端—逐頁轉圖與解析服務整合 |
| 6 | 2 | 2.3 | 後端—SSE 即時進度與檔案 URL |
| 7 | 3 | 3.1 | 後端—PDF 列表與詳情 API |
| 8 | 4 | 4.1 | CLI -i / -o 解析 PDF 並輸出 |
| 9 | 4 | 4.2 | CLI -t 離線簽發 JWT |
| 10 | 5 | 5.1 | MCP Server—JWT 驗證與 list_pdf 工具 |

---

## Story 1.1: 後端—用戶資料表與註冊 API

**Epic 1: 用戶認證與帳號**

As a 未註冊用戶, I want 以 username、email、密碼註冊, So that 可經管理員啟用後登入使用服務。

**Acceptance Criteria:**
- **Given** 專案已有 Go API 專案骨架與 PostgreSQL 連線（GORM）
- **When** 呼叫 POST /api/v1/auth/register，body 含 username、email、password
- **Then** 建立 user 紀錄（username、email、password_hash、state=2、created_at），回傳 201 與用戶 id（不回傳密碼）
- **And** username、email 不可與既有用戶重複，否則 409；必填欄位缺漏則 400

**Story 1.1 實作紀錄（Dev Agent）**
- **框架**：**Gin**（非標準庫 net/http）。路由：`gin.Default()`、`Group("/api/v1")`、`POST /auth/register`。
- **實作**：api/ Go 專案骨架、GORM + PostgreSQL、User 模型（username, email, password_hash, state, created_at）、POST /api/v1/auth/register（`c.ShouldBindJSON`、必填驗證、username/email 唯一 409、bcrypt 雜湊、state=2、`c.JSON(201, RegisterResponse{ID})`）。
- **測試**：internal/handlers/register_test.go 使用 **github.com/glebarez/sqlite**（純 Go、無 CGO）in-memory，避免 `exec format error`；`setupRouter(db)` 註冊 Register。涵蓋：成功 201 + id、缺欄位 400、重複 username 409、重複 email 409、GET 405。可執行 `CGO_ENABLED=0 go test ./...`。
- **檔案**：api/go.mod（含 github.com/gin-gonic/gin）, api/main.go（gin router + Group）, api/.env.example, api/internal/config/config.go, api/internal/db/db.go, api/internal/models/user.go, api/internal/handlers/register.go（gin.HandlerFunc）, api/internal/handlers/register_test.go（gin 測試用 setupRouter）。
- **本地驗證**：`cd api && go mod tidy && go test ./...`。

---

## Story 1.2: 後端—登入與 JWT 簽發

**Epic 1: 用戶認證與帳號**

As a 已註冊且已啟用用戶, I want 以 username/email 與密碼登入, So that 取得 JWT 以存取需權限的 API。

**Acceptance Criteria:**
- **Given** user 存在且 state=1（active）
- **When** 呼叫 POST /api/v1/auth/login，body 含 username 或 email 與 password
- **Then** 驗證密碼正確後以 JWT_SECRET 簽發 JWT（sub=user_id、過期可配置），回傳 200 與 { token }
- **And** 若 user 不存在或密碼錯誤回傳 401；若 state=2（inactive）回傳 403 與明確說明（例如「帳號未啟用，請聯絡管理員」），不發放 JWT

**Story 1.2 實作紀錄（Dev Agent）**
- **實作**：config 新增 JWT_SECRET、JWT_EXPIRY（可選，預設 24h）；POST /api/v1/auth/login（body: username 或 email + password、必填驗證）；依 username 或 email 查 user；state=2 回傳 403 與「帳號未啟用，請聯絡管理員」；密碼錯誤或無此用戶回傳 401；以 github.com/golang-jwt/jwt/v5 HS256 簽發 JWT（sub=user_id、exp/iat 可配置過期），回傳 200 與 { token }。
- **測試**：internal/handlers/login_test.go 使用 sqlite in-memory、testLoginConfig()；涵蓋：以 username 登入成功 200 + token、以 email 登入成功、用戶不存在 401、密碼錯誤 401、inactive 用戶 403 且 error 為「帳號未啟用，請聯絡管理員」、缺欄位 400、GET 404。
- **檔案**：api/internal/config/config.go（JWTSecret、JWTExpiry）、api/.env.example（JWT_SECRET、JWT_EXPIRY）、api/internal/handlers/login.go（LoginRequest/LoginResponse、Login(db, cfg)）、api/internal/handlers/login_test.go、api/main.go（註冊 POST /auth/login、啟動時要求 JWT_SECRET）、api/go.mod（github.com/golang-jwt/jwt/v5）。
- **本地驗證**：`cd api && go mod tidy && go test ./...`（若遇 exec format error 可加 `GOOS=darwin GOARCH=arm64`）。

---

## Story 1.3: 後端—登出與受保護 Route Middleware

**Epic 1: 用戶認證與帳號**

As a 已登入用戶, I want 可登出並以 JWT 存取受保護 API, So that 登出後 token 失效且僅 active 用戶可呼叫需權限的 API。

**Acceptance Criteria:**
- **Given** 已實作登入與 JWT 簽發
- **When** 實作 POST /api/v1/auth/logout（可選：將 token 列入黑名單或僅前端丟棄）
- **And** 需權限的 route 使用 middleware：驗證 Authorization Bearer JWT、解出 user_id、查 DB 確認 user.state==1
- **Then** JWT 無效或過期回傳 401；state!=1 回傳 403；通過則放行至 handler

**Story 1.3 實作紀錄（Dev Agent）**
- **實作**：POST /api/v1/auth/logout **需通過 RequireJWT**（與 /me 同），僅已登入用戶可呼叫登出，middleware 解出 user_id 後放行至 handler，handler 回傳 200（前端丟棄 token，未實作黑名單）；middleware RequireJWT(userRepo, cfg)：讀取 Authorization Bearer、以 JWT_SECRET 驗證 JWT（HS256）、解出 sub 為 user_id、經 repo 查 DB 確認 user 存在且 state==1；無/無效/過期 token 回傳 401；state!=1 回傳 403；通過則 c.Set(UserIDKey, userID) 並放行。受保護路由：GET /api/v1/me、POST /api/v1/auth/logout 皆掛 RequireJWT。
- **測試**：internal/handlers/logout_test.go（**無 token 呼叫 /auth/logout 回傳 401**；帶有效 JWT 呼叫 /auth/logout 回傳 200）；internal/handlers/me_test.go（setupRouterWithAuth 含 Register/Login、**Logout 與 GET /me 皆掛 RequireJWT**）；涵蓋：/me 無 token 401、無效 token 401、過期 token 401、active 用戶 200 + user_id、inactive 用戶 403。
- **檔案**：api/internal/middleware/auth.go（UserIDKey、RequireJWT）、api/internal/handlers/logout.go、api/internal/handlers/me.go、api/internal/handlers/logout_test.go、api/internal/handlers/me_test.go、api/main.go（**POST /auth/logout 與 GET /me 皆為 RequireJWT + handler**）。
- **本地驗證**：`cd api && go test ./...`（若遇 exec format error 可加 `GOOS=darwin GOARCH=arm64`；若快取權限問題可加 `GOCACHE=$(pwd)/.cache`）。

---

## Story 2.1: 後端—串流上傳 API 與儲存目錄

**Epic 2: PDF 上傳與即時解析**

As a 已登入用戶, I want 以串流方式上傳 PDF, So that 不需先將整檔載入記憶體即可開始處理。

**Acceptance Criteria:**
- **Given** 用戶已通過 JWT middleware，且 DATA_ROOT 已配置
- **When** 呼叫 POST /api/v1/pdfs/upload（body 為 PDF 二進位串流或 multipart）
- **Then** 在 {DATA_ROOT}/{user_id}/{pdf_id}/ 建立目錄（pdf_id 由 API 產生），將 PDF 寫入該目錄（如 original.pdf）
- **And** 建立 pdf 紀錄（user_id、filename、total_pages 待解析後更新、status=pending），回傳 202 與 { pdf_id, job_id }；若設定 MAX_FILE_SIZE_MB 則超過回傳 413；支援使用者重試

**Story 2.1 實作紀錄（Dev Agent）**
- **實作**：config 新增 DATA_ROOT（必填）、MAX_FILE_SIZE_MB（選填，0=不限制）；PDF 模型（id, user_id, pdf_id UUID, filename, total_pages=0, status=pending, created_at）；PdfRepo.Create；POST /api/v1/pdfs/upload 需 RequireJWT，multipart form file key "file"，在 {DATA_ROOT}/{user_id}/{pdf_id}/ 建立目錄、寫入 original.pdf，建立 pdf 紀錄，回傳 202 與 { pdf_id, job_id }（job_id 與 pdf_id 相同）；MAX_FILE_SIZE_MB>0 時以 io.LimitReader 限制寫入，超過回傳 413；無 DATA_ROOT 回傳 500；無 token 401；無檔案 400。
- **測試**：internal/handlers/upload_test.go（testDBWithPDF 含 User+PDF migration、setupRouterWithUpload 含 upload）；涵蓋：成功上傳 202 + pdf_id/job_id、目錄與 original.pdf 存在、DB 有 pdf 紀錄；無 token 401；無 file 欄位 400；MAX_FILE_SIZE_MB=1 且檔>1MB 回傳 413。
- **檔案**：api/internal/config/config.go（DataRoot、MaxFileSizeMB）、api/.env.example（DATA_ROOT、MAX_FILE_SIZE_MB）、api/internal/models/pdf.go、api/internal/repo/pdf_repo.go、api/internal/db/db.go（AutoMigrate PDF）、api/internal/handlers/upload.go、api/internal/handlers/upload_test.go、api/main.go（DATA_ROOT 必填、pdfRepo、POST /pdfs/upload + RequireJWT）、api/go.mod（github.com/google/uuid）。
- **本地驗證**：`cd api && go mod tidy && go test ./...`（若遇 exec format error 可加 `GOOS=darwin GOARCH=arm64`；若快取權限問題可加 `GOCACHE=$(pwd)/.cache`）。

---

## Story 2.2: 後端—逐頁轉圖與解析服務整合

**Epic 2: PDF 上傳與即時解析**

As a 系統, I want 將 PDF 逐頁轉成圖片並呼叫解析服務取得每頁文字, So that 每完成一頁即可寫入 DB 與檔案並供 SSE 推送。

**Acceptance Criteria:**
- **Given** 已存在上傳後的 PDF 檔案與 pdf 紀錄
- **When** 背景或同步流程依架構選定方式（Go 內建 pdf 庫或呼叫 Python parser）逐頁轉圖，每頁存為 {DATA_ROOT}/{user_id}/{pdf_id}/page_{N}.png
- **Then** 每頁轉完後呼叫圖→文服務（Python OpenAI 多模態），取得文字後寫入 {pdf_id}/page_{N}.txt 與 DB page 紀錄；不標「解析失敗」，僅結果較不精準
- **And** 更新 pdf 的 total_pages、status；串流上傳與逐頁處理盡量控制記憶體使用（NFR1）

**Story 2.2 實作紀錄（Dev Agent）**
- **實作**：Page 模型（id, pdf_id, page_index, image_path, text_path, created_at）；PdfRepo 新增 GetByPdfID、Update；PDF status 新增 processing、completed；PageRepo.Create；Parser 介面（**PDFToImagesStream**(pdfPath, outDir, onPage)、ImageToText(imagePath)）；Stub 實作：PDFToImagesStream 產出一張佔位 page_1.png 並呼叫 onPage(1, path)；Pipeline.Process(pdfID)：載入 pdf、設 status=processing、呼叫 **Parser.PDFToImagesStream**，在 onPage callback 內逐頁 ImageToText、寫入 page_N.txt、建立 Page 紀錄、Publish SSE（每頁即時推送）；stream 結束後更新 pdf total_pages 與 status=completed；上傳 handler 在建立 pdf 紀錄後以 goroutine 啟動 pipeline.Process(pdfID)。
- **逐頁 SSE 更新**：Parser 改為 PDFToImagesStream(..., onPage)；每轉完一頁即呼叫 onPage，Pipeline 在 callback 內完成該頁圖→文、寫檔、DB、Publish SSE。Python parser.py 改為每頁輸出一行 NDJSON（{"page":i,"filename":"..."}），結束輸出 {"done":true}；PythonParser 以 stdout pipe 逐行讀取並呼叫 onPage。
- **測試**：upload_test 傳入 nil pipeline 維持同步行為；testDBWithPDF 含 Page migration。
- **檔案**：api/internal/models/page.go、api/internal/models/pdf.go（PDFStatusProcessing、PDFStatusCompleted）、api/internal/repo/pdf_repo.go（GetByPdfID、Update）、api/internal/repo/page_repo.go、api/internal/db/db.go（AutoMigrate Page）、api/internal/parser/parser.go、api/internal/parser/stub.go、api/internal/pipeline/pipeline.go、api/internal/handlers/upload.go（接受 pipeline、go pl.Process）、api/main.go（pageRepo、parser.NewStub、pipeline.New、Upload(cfg, pdfRepo, pl)）。
- **本地驗證**：`cd api && go build ./... && go test ./...`。

---

## Story 2.3: 後端—SSE 即時進度與檔案 URL

**Epic 2: PDF 上傳與即時解析**

As a 已登入用戶, I want 訂閱上傳任務的即時進度, So that 即時看到目前第幾頁與該頁圖片、文字。

**Acceptance Criteria:**
- **Given** 已有 job_id 或 pdf_id 對應的處理流程
- **When** 用戶呼叫 GET /api/v1/jobs/{job_id}/events（或 GET /api/v1/pdfs/{pdf_id}/events），且帶有效 JWT、為該 pdf 的擁有者
- **Then** 回傳 SSE stream；每完成一頁推送一筆 event（如 { page, image_url, text }），image_url 為可存取該圖的 API URL；全部完成後送結束 event 並 close
- **And** 提供 GET /api/v1/files/:user_id/:pdf_id/:filename 或等同 route 供前端與 list_pdf 取得圖片／文字檔（需驗證 JWT 與擁有權）

**Story 2.3 實作紀錄（Dev Agent）**
- **實作**：events.Registry（Subscribe/Publish）供 job 進度訂閱；Pipeline.SetRegistry(reg)，在 PDFToImagesStream 的 onPage callback 內每完成一頁即 Publish(PageEvent)、全部完成 Publish(DoneEvent)；GET /api/v1/jobs/:job_id/events 與 GET /api/v1/pdfs/:pdf_id/events 皆掛 RequireJWT，驗證 pdf 擁有者後 Subscribe，回傳 text/event-stream，每筆 event: page 含 page、image_url（由 request scheme+host 組 /api/v1/files/user_id/pdf_id/filename）、text，結束送 event: end 並 close；GET /api/v1/files/:user_id/:pdf_id/:filename 掛 RequireJWT，驗證 path user_id 與 JWT user_id 一致、filename 不含 ..、path 在 DATA_ROOT 下，以 c.FileAttachment 提供檔案。
- **測試**：internal/handlers/job_events_test.go 涵蓋無 token 401、job 不存在 404、非擁有者 403、成功 SSE 收到 page 與 end、/pdfs/:pdf_id/events 路由；internal/handlers/files_test.go 涵蓋無 token 401、非擁有者 403、檔名含 .. 回傳 400、成功 200 與檔案內容。
- **檔案**：api/internal/events/progress.go（Registry、PageEvent、DoneEvent、JobEvent）、api/internal/pipeline/pipeline.go（SetRegistry、Publish 每頁與 Done）、api/internal/handlers/job_events.go（JobEventsSSE、schemeHost）、api/internal/handlers/files.go（ServeFile）、api/internal/handlers/job_events_test.go、api/internal/handlers/files_test.go、api/main.go（reg、pl.SetRegistry、GET jobs/:job_id/events、GET pdfs/:pdf_id/events、GET files/:user_id/:pdf_id/:filename）。
- **本地驗證**：`cd api && GOOS=darwin GOARCH=arm64 go test ./...`（若遇 exec format error 加 GOOS/GOARCH；若快取權限問題可加 GOCACHE=$(pwd)/.cache）。

---

## Story 3.1: 後端—PDF 列表與詳情 API

**Epic 3: PDF 列表與詳情檢視**

As a 已登入用戶, I want 取得我的 PDF 列表與單一 PDF 詳情（含各頁圖片與文字 URL）, So that 前端可顯示列表並進入詳情頁。

**Acceptance Criteria:**
- **Given** 用戶已通過 JWT middleware
- **When** 呼叫 GET /api/v1/pdfs → 回傳該 user_id 下所有 pdf 列表，每筆含 id、filename、total_pages、created_at（及可選 status）
- **When** 呼叫 GET /api/v1/pdfs/:id，且 id 屬於該用戶 → 回傳該 PDF 的 id、filename、total_pages、各頁 image_url 列表、各頁 text_url 列表（順序與頁序一致），與 PRD/架構 list_pdf 格式對齊

**Story 3.1 實作紀錄（Dev Agent）**
- **實作**：PdfRepo 新增 GetByID(id)、ListByUserID(userID)（Order created_at DESC）；PageRepo 新增 ListByPdfID(pdfID)（Order page_index ASC）。GET /api/v1/pdfs 掛 RequireJWT，取 user_id，ListByUserID，回傳 200 與 { pdfs: [{ id, filename, total_pages, status, created_at }] }。GET /api/v1/pdfs/:id 掛 RequireJWT，解析 :id 為 uint，GetByID，驗證 pdf.UserID == user_id（否則 403），ListByPdfID(pdf.ID)，以 request scheme+host 組 baseURL，回傳 { id, filename, total_pages, image_urls, text_urls }（image_urls/text_urls 為 /api/v1/files/user_id/pdf_id/filename 列表，順序與頁序一致）。
- **測試**：internal/handlers/pdfs_test.go 涵蓋 ListPDFs 無 token 401、成功 200 且 pdfs 含兩筆（DESC 序）；GetPDFDetail 無 token 401、id 不存在 404、非擁有者 403、成功 200 且含 image_urls/text_urls。
- **檔案**：api/internal/repo/pdf_repo.go（GetByID、ListByUserID）、api/internal/repo/page_repo.go（ListByPdfID）、api/internal/handlers/pdfs.go（ListPDFs、GetPDFDetail、ListPDFItem、PDFDetailResponse）、api/internal/handlers/pdfs_test.go、api/main.go（GET /pdfs、GET /pdfs/:id）。
- **本地驗證**：`cd api && GOOS=darwin GOARCH=arm64 go test ./...`（若遇 exec format error 加 GOOS/GOARCH；若快取權限問題可加 GOCACHE=$(pwd)/.cache）。

---

## Story 4.1: CLI -i / -o 解析 PDF 並輸出

**Epic 4: CLI 工具**

As a 維運或本地用戶, I want 以 CLI 指定 -i PDF 路徑與 -o 輸出目錄（選填）, So that 在本機產出逐頁圖片與文字檔至指定目錄。

**Acceptance Criteria:**
- **Given** CLI 可執行（Go 或 Python 實作）
- **When** 執行 cli -i /path/to/file.pdf → 預設輸出目錄為當前目錄下 pdf_parse_output；若目錄不存在則建立
- **When** 執行 cli -i /path/to/file.pdf -o /path/to/out → 輸出目錄為 /path/to/out；若不存在則建立
- **And** 依架構將 PDF 逐頁轉圖並呼叫圖→文服務，產出 page_001.png、page_001.txt 等至輸出目錄（或依實作命名）

**Story 4.1 實作紀錄（Dev Agent）**
- **實作**：Go CLI 於 api/cmd/cli/main.go。flag -i（必填，input PDF）、-o（選填，預設 pdf_parse_output）；若 -o 目錄不存在則 os.MkdirAll；Parser 與 API 共用：若環境變數 PARSER_SCRIPT_PATH 已設定且檔案存在則 NewPython，否則 NewStub；呼叫 parser.PDFToImagesStream(pdfPath, outDir, onPage)，在 onPage 內 ImageToText、寫入 page_N.txt；Python 端產出 page_1.png 等，檔名依實作命名。
- **檔案**：api/cmd/cli/main.go。
- **執行**：`cd api && go build -o cli ./cmd/cli` 後 `./cli -i /path/to/file.pdf [-o /path/to/out]`；若使用 Python 轉圖需設 PARSER_SCRIPT_PATH（指向 parser/parser.py 絕對路徑）。

---

## Story 4.2: CLI -t 離線簽發 JWT

**Epic 4: CLI 工具**

As a 維運或本地用戶, I want 以 -t uid 取得可用的 JWT, So that 不需經由登入 API 即可取得 token 供 MCP 或手動呼叫 API 使用。

**Acceptance Criteria:**
- **Given** CLI 可讀取 JWT_SECRET（環境變數或設定檔）
- **When** 執行 cli -t {user_uid}
- **Then** 以 HS256 簽發 JWT（sub=uid、過期時間可配置），將 token 輸出至 stdout 或指定檔案
- **And** 不呼叫後端 API；密鑰與後端一致或使用獨立 CLI 用 secret（文件說明用途）

**Story 4.2 實作紀錄（Dev Agent）**
- **實作**：同一 CLI（api/cmd/cli）新增 flag -t（user_uid）；若 -t 有值則進入 token 模式：讀取 JWT_SECRET（必填）、JWT_EXPIRY（選填，同 config 預設 24h），以 HS256 簽發 JWT（sub=uid、iat、exp），將 token 輸出至 stdout；不呼叫後端 API。密鑰與後端一致（共用 JWT_SECRET 環境變數）。
- **檔案**：api/cmd/cli/main.go（runToken、config.Load、jwt.SignedString）。
- **執行**：`JWT_SECRET=xxx ./cli -t 1` 或 `JWT_SECRET=xxx JWT_EXPIRY=1h ./cli -t 1`。

---

## Story 5.1: MCP Server—JWT 驗證與 list_pdf 工具

**Epic 5: MCP Server 與 list_pdf**

As a MCP 客戶端（如 AI 助理）, I want 傳入用戶 JWT 後呼叫 list_pdf 工具, So that 取得該用戶所有 PDF 的 id、檔名、頁數、所有圖片網址、所有文字檔案網址。

**Acceptance Criteria:**
- **Given** MCP Server（Python）已啟動，可讀取 JWT_SECRET（與 API 一致）
- **When** 客戶端連線時傳入 JWT（依 MCP 協定）→ 驗證 JWT 有效且未過期，解出 user_id
- **When** 客戶端呼叫 list_pdf 工具 → 回傳該 user_id 下所有 PDF，每筆含：pdf id、檔名、頁數、所有圖片網址列表、所有文字檔案網址列表（順序與頁序一致）；URL 可為 API 的 file serving route 或 MCP 可解析的基底 URL
- **And** JWT 無效或過期則拒絕工具呼叫

**Story 5.1 實作紀錄（Dev Agent）**
- **實作**：MCP Server 使用 **FastMCP**（mcp.server.fastmcp.FastMCP），Python 獨立行程。讀取 JWT_SECRET（與 API 一致）、API_BASE_URL（Go API 基底 URL）；**list_pdf** 工具接受參數 token（JWT），以 PyJWT HS256 驗證、解出 sub 為 user_id；驗證失敗或過期則 raise ValueError，拒絕工具呼叫。成功後以 Authorization: Bearer &lt;token&gt; 呼叫 GET /api/v1/pdfs 取得列表，再對每筆 GET /api/v1/pdfs/:id 取得 image_urls、text_urls（API 已回傳完整 URL），回傳 list of { id, filename, total_pages, image_urls, text_urls }。transport 使用 stdio（`mcp.run(transport="stdio")`），供 Cursor／MCP 客戶端連線。
- **檔案**：mcp_server/server.py（FastMCP、_verify_token、list_pdf tool、dotenv 載入 .env）、mcp_server/requirements.txt（mcp、PyJWT、requests）、mcp_server/.env.example（JWT_SECRET、API_BASE_URL）、mcp_server/.gitignore。
- **執行**：`cd mcp_server && python -m venv .venv && source .venv/bin/activate && pip install -r requirements.txt`，設定 .env 後 `python server.py`（stdio）；或 `uv run server.py`。MCP 客戶端需將 list_pdf 的 token 參數傳入用戶 JWT。

---

*完整 Epics 與 Stories 見 [doc/epics.md](epics.md)。前端執行清單見 [doc/frontend-execution.md](frontend-execution.md)。*
