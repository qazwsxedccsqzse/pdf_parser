# Parser（PDF→圖、圖→文）

Go API 以 subprocess 呼叫本腳本，實作 PDF 逐頁轉圖與圖→文（OpenAI 多模態）。

## 依賴

- **Python 3**
- **poppler**：`pdf2image` 需要系統先安裝 poppler（見下方安裝步驟）。
- **pip 套件**：`pdf2image`、`openai`、`google-genai`（Gemini 用）、`python-dotenv`（載入 parser/.env）；Pillow 會由 pdf2image 一併安裝。

---

## 怎麼安裝 parser.py 會用到的套件

macOS（Homebrew Python）預設不允許用 `pip install` 裝到系統，會出現 `externally-managed-environment`。請用 **虛擬環境** 安裝：

### 1. 安裝系統依賴（poppler）

`pdf2image` 轉 PDF 需要系統的 poppler：

```bash
brew install poppler
```

### 2. 建立虛擬環境並安裝 pip 套件

在專案根目錄或 `parser/` 目錄下：

```bash
cd parser
python3 -m venv .venv
source .venv/bin/activate   # Windows: .venv\Scripts\activate
pip install -r requirements.txt
```

之後要執行 `parser.py` 時，**先啟動同一個 venv** 再跑，或直接用該 venv 的 python：

```bash
source .venv/bin/activate
python3 parser.py pdf-to-images --pdf /path/to/file.pdf --out /path/to/out
```

### 3. 給 Go API / CLI 使用時

Go 是用 `exec.Command(pythonExec, scriptPath, ...)` 呼叫，預設會用系統的 `python3`，**不會**自動用你的 venv。

兩種做法任選其一：

- **做法 A**：在呼叫前先啟動 venv，並用 venv 裡的 `python` 當成 `PARSER_PYTHON`：
  ```bash
  export PARSER_SCRIPT_PATH="/Users/neil/Desktop/projects/pdf_parser/parser/parser.py"
  export PARSER_PYTHON="/Users/neil/Desktop/projects/pdf_parser/parser/.venv/bin/python3"
  ```
  再啟動 API 或執行 CLI。

- **做法 B**：不用 venv，用 `pipx` 或 Homebrew 裝到獨立環境（僅供參考）：
  ```bash
  brew install pipx && pipx ensurepath
  pipx install pdf2image openai
  ```
  再用 `pipx run` 或該環境的 python 當成 `PARSER_PYTHON`（依你實際路徑設定）。

**建議**：在 `parser/` 下用 `.venv`（做法 A），並把 `PARSER_PYTHON` 指到 `parser/.venv/bin/python3`。

---

## 安裝（若允許系統 pip 時）

若你的環境允許對系統 Python 用 pip（例如 Linux 或未受 PEP 668 限制）：

```bash
brew install poppler   # macOS
pip install -r requirements.txt
```

## 環境變數（選填）

parser 啟動時會自動從 **parser/.env** 載入變數。可複製 `parser/.env.example` 為 `parser/.env` 並填入 key。

- **IMAGE_TO_TEXT_PROVIDER**：圖→文使用的模型來源，可選 `openai`、`gemini`、`local`、`grok`；未設時預設 `openai`。
- **OPENAI_API_KEY**：provider 為 `openai` 時使用；未設定則回傳空字串。
- **GEMINI_API_KEY** 或 **GOOGLE_API_KEY**：provider 為 `gemini` 時使用。
- **GEMINI_IMAGE_MODEL**：Gemini 模型名稱，未設時預設 `gemini-2.0-flash`。
- `local`、`grok` 為預留，目前回傳空字串，日後可實作。

## 用法（供 Go 呼叫）

### PDF → 圖

```bash
python3 parser.py pdf-to-images --pdf <絕對路徑 PDF> --out <絕對路徑輸出目錄>
```

- 輸出：目錄下產生 `page_1.png`, `page_2.png`, ...
- stdout：單行 JSON `{"filenames": ["page_1.png", "page_2.png", ...]}`（成功）或 `{"error": "說明"}`（失敗）。

### 圖 → 文

```bash
python3 parser.py image-to-text --image <絕對路徑圖片>
```

- stdout：單行 JSON `{"text": "辨識出的文字"}` 或 `{"text": ""}`。

## Go API 接線

在 api 目錄下，若需使用 Python parser，可設環境變數（或 .env）：

- **PARSER_SCRIPT_PATH**：`parser.py` 的路徑（相對或絕對），例如從 `api/` 執行時設 `../parser/parser.py`。
- **PARSER_PYTHON**：Python 執行檔，預設 `python3`。

未設定或檔案不存在時，API 使用 stub（佔位圖與空文字）。
