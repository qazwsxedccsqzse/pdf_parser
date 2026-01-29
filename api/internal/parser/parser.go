package parser

// Parser 提供 PDF 逐頁轉圖與圖→文能力，實作可為 stub 或呼叫 Python/OpenAI。
type Parser interface {
	// PDFToImages 將 PDF 逐頁轉成圖片，寫入 outDir（檔名 page_1.png, page_2.png ...），回傳產生的檔名列表。
	PDFToImages(pdfPath, outDir string) (imageFilenames []string, err error)
	// ImageToText 依圖片路徑呼叫圖→文服務，回傳該頁文字。
	ImageToText(imagePath string) (text string, err error)
}
