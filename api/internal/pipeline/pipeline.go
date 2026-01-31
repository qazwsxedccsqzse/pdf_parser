package pipeline

import (
	"fmt"
	"os"
	"path/filepath"

	"pdf_parser/api/internal/events"
	"pdf_parser/api/internal/models"
	"pdf_parser/api/internal/parser"
	"pdf_parser/api/internal/repo"
)

// Pipeline 依序執行：PDF→圖、圖→文、寫檔與 DB、更新 pdf；可選註冊 Registry 以推送 SSE 進度。
type Pipeline struct {
	dataRoot string
	pdfRepo  repo.PdfRepo
	pageRepo repo.PageRepo
	parser   parser.Parser
	reg      *events.Registry
}

func New(dataRoot string, pdfRepo repo.PdfRepo, pageRepo repo.PageRepo, p parser.Parser) *Pipeline {
	return &Pipeline{
		dataRoot: dataRoot,
		pdfRepo:  pdfRepo,
		pageRepo: pageRepo,
		parser:   p,
	}
}

// SetRegistry 設定進度事件註冊，供 SSE 訂閱；nil 表示不推送。
func (p *Pipeline) SetRegistry(reg *events.Registry) {
	p.reg = reg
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

	var lastPageIndex int
	err = p.parser.PDFToImagesStream(pdfPath, dir, func(pageIndex int, imagePath string) error {
		lastPageIndex = pageIndex
		imgName := filepath.Base(imagePath)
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

		// TODO: 把 text 透過 LLM 轉成向量, 存在 pgvector 中

		if p.reg != nil {
			p.reg.Publish(pdfID, events.JobEvent{
				Page: &events.PageEvent{
					Page:      pageIndex,
					ImagePath: imgName,
					TextPath:  txtName,
					Text:      text,
				},
				Done: false,
			})
		}
		return nil
	})
	if err != nil {
		pdf.Status = models.PDFStatusPending
		_ = p.pdfRepo.Update(pdf)
		return
	}

	if p.reg != nil {
		p.reg.Publish(pdfID, events.JobEvent{Done: true})
	}
	pdf.TotalPages = lastPageIndex
	pdf.Status = models.PDFStatusCompleted
	_ = p.pdfRepo.Update(pdf)
}
