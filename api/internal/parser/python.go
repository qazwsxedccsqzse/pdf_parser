package parser

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log"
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

type imageToTextOut struct {
	Text  string `json:"text"`
	Error string `json:"error"`
}

func (p *PythonParser) PDFToImagesStream(pdfPath, outDir string, onPage func(pageIndex int, imagePath string) error) error {
	fmt.Println("[parser python] PDFToImagesStream")
	absPdf, err := filepath.Abs(pdfPath)
	if err != nil {
		fmt.Println("[parser python] filepath.Abs(pdfPath) error = ", err)
		return err
	}
	absOut, err := filepath.Abs(outDir)
	if err != nil {
		fmt.Println("[parser python] filepath.Abs(outDir) error = ", err)
		return err
	}
	fmt.Println("[parser python] pdfPath = ", pdfPath)
	fmt.Println("[parser python] PythonExec = ", p.PythonExec)
	fmt.Println("[parser python] ScriptPath = ", p.ScriptPath)
	fmt.Println("[parser python] absPdf = ", absPdf)
	fmt.Println("[parser python] absOut = ", absOut)
	cmd := exec.Command(p.PythonExec, p.ScriptPath, "pdf-to-images", "--pdf", absPdf, "--out", absOut)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("pdf-to-images stdout pipe: %w", err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("pdf-to-images start: %w", err)
	}
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Bytes()
		fmt.Println("[parser python] line = ", string(line))
		var obj map[string]interface{}
		if err := json.Unmarshal(line, &obj); err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return fmt.Errorf("pdf-to-images invalid json: %w", err)
		}
		if errMsg, ok := obj["error"].(string); ok && errMsg != "" {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return fmt.Errorf("pdf-to-images: %s", errMsg)
		}
		if done, _ := obj["done"].(bool); done {
			break
		}

		// 這裡必須跟 python 的 parser.py 的 pdf-to-images 的 output 格式一致
		pageVal, okPage := obj["page"]
		filenameVal, okFile := obj["filename"]
		if !okPage || !okFile {
			continue
		}

		page, _ := toInt(pageVal)
		filename, _ := filenameVal.(string)
		if page <= 0 || filename == "" {
			continue
		}
		imagePath := filepath.Join(absOut, filename)
		if err := onPage(page, imagePath); err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return fmt.Errorf("pdf-to-images read: %w", err)
	}
	if err := cmd.Wait(); err != nil {
		if stderr.Len() > 0 {
			return fmt.Errorf("pdf-to-images: %v: %s", err, stderr.String())
		}
		return fmt.Errorf("pdf-to-images: %w", err)
	}
	return nil
}

func toInt(v interface{}) (int, bool) {
	switch x := v.(type) {
	case float64:
		return int(x), true
	case int:
		return x, true
	default:
		return 0, false
	}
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
		log.Printf("[error1]image-to-text: %v, stdout: %s", err, stdout.String())
		return "", nil
	}
	if out.Error != "" {
		log.Printf("[error2]image-to-text: %s, stdout: %s", out.Error, stdout.String())
		return "", nil
	}
	return out.Text, nil
}
