# 前端執行清單（Frontend Execution）

本文件依 [epics.md](epics.md) 抽出**前端相關 Stories**，按建議執行順序排列，供前端開發使用。對應架構見 [architecture.md](architecture.md)。後端 API 需依 [backend-execution.md](backend-execution.md) 先行或並行實作。

---

## 執行順序總覽

| 順序 | Epic | Story | 標題 |
|------|------|-------|------|
| 1 | 1 | 1.4 | 前端—註冊與登入登出頁面 |
| 2 | 2 | 2.4 | 前端—串流上傳與即時進度頁 |
| 3 | 3 | 3.2 | 前端—PDF 列表與詳情頁 |

---

## Story 1.4: 前端—註冊與登入登出頁面

**Epic 1: 用戶認證與帳號**

As a 用戶, I want 在 Web 上註冊、登入、登出, So that 可取得 JWT 並進入需登入的頁面。

**Acceptance Criteria:**
- **Given** 前端為 React + Tailwind + shadcn，已有 API base URL 設定
- **When** 用戶進入註冊頁，填寫 username、email、密碼並送出 → 呼叫 POST /api/v1/auth/register，成功後顯示「註冊成功，請聯絡管理員啟用帳號」
- **When** 用戶進入登入頁，填寫 username 或 email 與密碼並送出 → 呼叫 POST /api/v1/auth/login，成功則儲存 token（如 localStorage）並導向首頁／上傳頁；403 顯示「帳號未啟用，請聯絡管理員」；401 顯示帳密錯誤
- **And** 提供登出按鈕，登出時清除 token 並導向登入頁

---

## Story 2.4: 前端—串流上傳與即時進度頁

**Epic 2: PDF 上傳與即時解析**

As a 已登入用戶, I want 選擇 PDF 上傳並即時看到目前第幾頁與該頁圖片、文字, So that 體驗順暢、清楚知道處理進度。

**Acceptance Criteria:**
- **Given** 已實作上傳 API 與 SSE endpoint（後端 Story 2.1、2.3）
- **When** 用戶在「上傳」頁選擇 PDF 並送出 → 以 POST 串流或 multipart 上傳，取得 pdf_id/job_id 後訂閱 GET .../events 的 SSE
- **When** 每收到一筆 SSE 事件 → 更新 UI：目前第 N 頁、總頁數、該頁圖片、該頁轉譯文字；進度條或步驟清楚可見（PRD：清楚知道目前處理到第幾頁）
- **And** 收畢或錯誤時結束 SSE 並顯示完成或錯誤訊息；支援使用者重試（再次選擇同一檔案上傳）

---

## Story 3.2: 前端—PDF 列表與詳情頁

**Epic 3: PDF 列表與詳情檢視**

As a 已登入用戶, I want 看到我所有已轉換的 PDF 列表，並點擊進入詳情看每頁圖片與文字, So that 可檢視過往上傳結果。

**Acceptance Criteria:**
- **Given** 已實作 GET /api/v1/pdfs 與 GET /api/v1/pdfs/:id（後端 Story 3.1）
- **When** 用戶進入「PDF 列表」頁 → 呼叫 GET /api/v1/pdfs，以列表呈現（檔名、頁數、建立時間等）；點擊一筆則導向該 PDF 詳情頁
- **When** 用戶在詳情頁 → 呼叫 GET /api/v1/pdfs/:id，顯示該 PDF 所有頁的圖片與對應文字（依頁序）
- **And** 使用 shadcn 與 UI UX Pro Max 指引；前端為 Single Page Application

---

## Dev Agent Record

### Story 1.4（已完成）
- **實作**：Next.js 16 App Router、Tailwind、shadcn 風格 UI（Button、Input、Label、Card）。API base URL 由 `NEXT_PUBLIC_API_BASE_URL` 設定（`.env.example`）。註冊頁 `POST /api/v1/auth/register`，成功顯示「註冊成功，請聯絡管理員啟用帳號」。登入頁 `POST /api/v1/auth/login`，成功儲存 token 至 localStorage 並導向 `/upload`；403 顯示「帳號未啟用，請聯絡管理員」；401 顯示帳密錯誤。導覽列提供登出按鈕，登出時呼叫 `POST /api/v1/auth/logout`、清除 token、導向 `/login`。
- **決策**：JWT 存 localStorage；需登入頁面以 `AuthGuard` 客戶端檢查 token 並未登入時導向 `/login`。SSE 因瀏覽器 `EventSource` 無法帶自訂 header，改以 `fetch` 串流解析 SSE 並帶 `Authorization: Bearer`。

### Story 2.4（已完成）
- **實作**：上傳頁 `/upload` 以 multipart `POST /api/v1/pdfs/upload` 上傳 PDF，取得 `job_id` 後以 `subscribeJobEvents` 訂閱 `GET /api/v1/jobs/:job_id/events`（fetch + 串流解析）。每筆 `page` 事件更新 UI：目前第 N 頁、進度條、該頁圖片、該頁轉譯文字。`end` 事件顯示「處理完成」；錯誤顯示錯誤訊息。提供「再傳一次」重試。
- **決策**：總頁數由已收到之最大 `page` 推估；完成時進度條以最後一頁為 100%。

### Story 3.2（已完成）
- **實作**：PDF 列表頁 `/pdfs` 呼叫 `GET /api/v1/pdfs`，以 Card 列表呈現檔名、頁數、建立時間、狀態，點擊導向 `/pdfs/[id]`。詳情頁 `GET /api/v1/pdfs/:id` 顯示該 PDF 所有頁圖片與對應文字（依頁序）；文字檔以 fetch 帶 JWT 取得內容。
- **決策**：詳情頁圖片使用 `<img>`（API 回傳完整 URL）；文字以 `text_urls` 再請求並帶 Authorization。

### File List（變更檔案）

| 檔案 | 說明 |
|------|------|
| `frontend/.env.example` | API base URL 範例 |
| `frontend/src/lib/api.ts` | API 基底、token、register/login/logout/me、upload、listPdfs、getPdfDetail、subscribeJobEvents |
| `frontend/src/lib/utils.ts` | 既有（shadcn cn） |
| `frontend/src/components/ui/button.tsx` | 新增 |
| `frontend/src/components/ui/input.tsx` | 新增 |
| `frontend/src/components/ui/label.tsx` | 新增 |
| `frontend/src/components/ui/card.tsx` | 新增 |
| `frontend/src/components/nav.tsx` | 導覽、登出、登入／註冊連結 |
| `frontend/src/components/auth-guard.tsx` | 需登入頁面導向 /login |
| `frontend/src/app/layout.tsx` | 加入 Nav、metadata、lang=zh-TW |
| `frontend/src/app/page.tsx` | 首頁、登入／註冊連結 |
| `frontend/src/app/(auth)/register/page.tsx` | 註冊表單 |
| `frontend/src/app/(auth)/login/page.tsx` | 登入表單 |
| `frontend/src/app/upload/page.tsx` | 上傳頁（AuthGuard + UploadForm） |
| `frontend/src/app/upload/upload-form.tsx` | 上傳表單與 SSE 進度 UI |
| `frontend/src/app/pdfs/page.tsx` | PDF 列表頁 |
| `frontend/src/app/pdfs/[id]/page.tsx` | PDF 詳情頁（含 TextContent 取文字） |

---

*完整 Epics 與 Stories 見 [doc/epics.md](epics.md)。後端執行清單見 [doc/backend-execution.md](backend-execution.md)。*
