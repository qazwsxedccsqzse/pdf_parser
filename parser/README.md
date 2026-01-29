# Parser（PDF→圖、圖→文）

Go API 以 subprocess 呼叫本腳本，實作 PDF 逐頁轉圖與圖→文（OpenAI 多模態）。

## 依賴

- **Python 3**
- **poppler**：`pdf2image` 需要系統安裝 poppler（例如 `brew install poppler`、`apt install poppler-utils`）。
- **pip**：`pip install -r requirements.txt`

## 安裝

```bash
pip install -r requirements.txt
```

## 環境變數（選填）

- **OPENAI_API_KEY**：有設定時，`image-to-text` 會呼叫 OpenAI 視覺 API；未設定則回傳空字串。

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
