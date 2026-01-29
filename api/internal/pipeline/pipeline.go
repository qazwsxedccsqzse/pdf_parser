package pipeline

import (
	"fmt"
	"os"
	"path/filepath"

	"pdf_parser/api/internal/models"
	"pdf_parser/api/internal/parser"
	"pdf_parser/api/internal/repo"
)

// Pipeline 依序執行：PDF→圖、圖→文、寫檔與 DB、更新 pdf。
type Pipeline struct {
	dataRoot string
	pdfRepo  repo.PdfRepo
	pageRepo repo.PageRepo
	parser   parser.Parser
}

func New(dataRoot string, pdfRepo repo.PdfRepo, pageRepo repo.PageRepo, p parser.Parser) *Pipeline {
	return &Pipeline{
		dataRoot: dataRoot,
		pdfRepo:  pdfRepo,
		pageRepo: pageRepo,
		parser:   p,
	}
}

// Process 在背景處理單一 PDF：逐頁轉圖、圖→文、寫入 page_N.txt 與 DB、更新 pdf total_pages 與 status。
func (p *Pipeline) Process(pdfID string) {
	pdf, err := p.pdfRepo.GetByPdfID(pdfID)
	if err != nil {
		return
	}
	dir := filepath.Join(p.dataRoot, fmt.Sprintf("%d", pdf.UserID), pdfID)
	pdfPath := filepath.Join(dir, "original.pdf")
	if _, err := os.Stat(pdfPath); err != nil {
		return
	}

	pdf.Status = models.PDFStatusProcessing
	_ = p.pdfRepo.Update(pdf)

	imageFilenames, err := p.parser.PDFToImages(pdfPath, dir)
	if err != nil {
		pdf.Status = models.PDFStatusPending
		_ = p.pdfRepo.Update(pdf)
		return
	}

	for i, imgName := range imageFilenames {
		pageIndex := i + 1
		imagePath := filepath.Join(dir, imgName)
		text, _ := p.parser.ImageToText(imagePath)
		txtName := fmt.Sprintf("page_%d.txt", pageIndex)
		txtPath := filepath.Join(dir, txtName)
		_ = os.WriteFile(txtPath, []byte(text), 0644)

		page := models.Page{
			PdfID:     pdf.ID,
			PageIndex: pageIndex,
			ImagePath: imgName,
			TextPath:  txtName,
		}
		_ = p.pageRepo.Create(&page)
	}

	pdf.TotalPages = len(imageFilenames)
	pdf.Status = models.PDFStatusCompleted
	_ = p.pdfRepo.Update(pdf)
}
