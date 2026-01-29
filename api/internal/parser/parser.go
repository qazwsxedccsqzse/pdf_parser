package parser

// Parser 提供 PDF 逐頁轉圖與圖→文能力，實作可為 stub 或呼叫 Python/OpenAI。
type Parser interface {
	// PDFToImagesStream 逐頁轉圖，每寫入一頁就呼叫 onPage(pageIndex, imagePath)；若 onPage 回傳 error 可中止。
	PDFToImagesStream(pdfPath, outDir string, onPage func(pageIndex int, imagePath string) error) error
	// ImageToText 依圖片路徑呼叫圖→文服務，回傳該頁文字。
	ImageToText(imagePath string) (text string, err error)
}
