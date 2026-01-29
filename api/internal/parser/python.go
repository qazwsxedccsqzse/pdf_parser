package parser

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
)

// PythonParser 以 subprocess 呼叫 parser/parser.py，實作 Parser。
type PythonParser struct {
	PythonExec string
	ScriptPath string
}

// NewPython 建立 PythonParser，pythonExec 預設 "python3"，scriptPath 為 parser.py 的絕對路徑。
func NewPython(pythonExec, scriptPath string) *PythonParser {
	if pythonExec == "" {
		pythonExec = "python3"
	}
	return &PythonParser{PythonExec: pythonExec, ScriptPath: scriptPath}
}

type pdfToImagesOut struct {
	Filenames []string `json:"filenames"`
	Error     string   `json:"error"`
}

type imageToTextOut struct {
	Text  string `json:"text"`
	Error string `json:"error"`
}

func (p *PythonParser) PDFToImages(pdfPath, outDir string) ([]string, error) {
	absPdf, err := filepath.Abs(pdfPath)
	if err != nil {
		return nil, err
	}
	absOut, err := filepath.Abs(outDir)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(p.PythonExec, p.ScriptPath, "pdf-to-images", "--pdf", absPdf, "--out", absOut)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		var out pdfToImagesOut
		_ = json.Unmarshal(stdout.Bytes(), &out)
		if out.Error != "" {
			return nil, fmt.Errorf("pdf-to-images: %s", out.Error)
		}
		return nil, fmt.Errorf("pdf-to-images: %v: %s", err, stderr.String())
	}
	var out pdfToImagesOut
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		return nil, fmt.Errorf("pdf-to-images: invalid json: %w", err)
	}
	if out.Error != "" {
		return nil, fmt.Errorf("pdf-to-images: %s", out.Error)
	}
	return out.Filenames, nil
}

func (p *PythonParser) ImageToText(imagePath string) (string, error) {
	absPath, err := filepath.Abs(imagePath)
	if err != nil {
		return "", nil
	}
	cmd := exec.Command(p.PythonExec, p.ScriptPath, "image-to-text", "--image", absPath)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	_ = cmd.Run()
	var out imageToTextOut
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		return "", nil
	}
	if out.Error != "" {
		return "", nil
	}
	return out.Text, nil
}
