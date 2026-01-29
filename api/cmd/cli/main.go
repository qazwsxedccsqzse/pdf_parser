package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"pdf_parser/api/internal/config"
	"pdf_parser/api/internal/parser"

	"github.com/golang-jwt/jwt/v5"
)

const defaultOutDir = "pdf_parse_output"

func main() {
	loadEnvFromExecDir()
	input := flag.String("i", "", "input PDF path (required for parse mode)")
	output := flag.String("o", defaultOutDir, "output directory (default: "+defaultOutDir+")")
	tokenUID := flag.String("t", "", "user uid: sign JWT offline and print to stdout (no API call)")
	flag.Parse()

	if *tokenUID != "" {
		runToken(*tokenUID)
		return
	}

	if *input == "" {
		log.Fatal("usage: cli -i /path/to/file.pdf [-o /path/to/out]  OR  cli -t <user_uid>")
	}

	pdfPath, err := filepath.Abs(*input)
	if err != nil {
		log.Fatalf("input path: %v", err)
	}
	if _, err := os.Stat(pdfPath); err != nil {
		log.Fatalf("input file: %v", err)
	}

	outDir, err := filepath.Abs(*output)
	if err != nil {
		log.Fatalf("output path: %v", err)
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		log.Fatalf("create output dir: %v", err)
	}

	p := newParser()
	if _, isStub := p.(*parser.Stub); isStub {
		log.Print("PARSER_SCRIPT_PATH not set or invalid: using stub parser; image-to-text will be empty. Set PARSER_SCRIPT_PATH and PARSER_PYTHON to use Python parser.")
	}
	if err := p.PDFToImagesStream(pdfPath, outDir, func(pageIndex int, imagePath string) error {
		text, _ := p.ImageToText(imagePath)
		txtName := fmt.Sprintf("page_%d.txt", pageIndex)
		txtPath := filepath.Join(outDir, txtName)
		if err := os.WriteFile(txtPath, []byte(text), 0644); err != nil {
			return err
		}
		log.Printf("page %d: %s -> %s", pageIndex, filepath.Base(imagePath), txtName)
		return nil
	}); err != nil {
		log.Fatalf("parse: %v", err)
	}
	log.Printf("done: output in %s", outDir)
}

func newParser() parser.Parser {
	scriptPath := os.Getenv("PARSER_SCRIPT_PATH")
	pythonExec := os.Getenv("PARSER_PYTHON")
	if pythonExec == "" {
		pythonExec = "python3"
	}
	if scriptPath != "" {
		abs, err := filepath.Abs(scriptPath)
		if err == nil {
			if _, err := os.Stat(abs); err == nil {
				return parser.NewPython(pythonExec, abs)
			}
		}
	}
	return parser.NewStub()
}

// loadEnvFromExecDir 從執行檔所在目錄的 .env 載入 KEY=VALUE 到 os.Environ，不覆蓋既有環境變數。
func loadEnvFromExecDir() {
	execPath, err := os.Executable()
	if err != nil {
		return
	}
	dir := filepath.Dir(execPath)
	envPath := filepath.Join(dir, ".env")
	data, err := os.ReadFile(envPath)
	if err != nil {
		return
	}
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.Index(line, "=")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		if key == "" {
			continue
		}
		if val != "" && len(val) >= 2 && (val[0] == '"' && val[len(val)-1] == '"' || val[0] == '\'' && val[len(val)-1] == '\'') {
			val = val[1 : len(val)-1]
		}
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, val)
		}
	}
}

func runToken(uidStr string) {
	cfg := config.Load()
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required for -t; set it in environment")
	}
	uid, err := strconv.ParseUint(uidStr, 10, 64)
	if err != nil {
		log.Fatalf("invalid uid for -t: %v", err)
	}
	now := time.Now()
	exp := now.Add(cfg.JWTExpiry)
	claims := jwt.MapClaims{
		"sub": float64(uid),
		"iat": now.Unix(),
		"exp": exp.Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		log.Fatalf("sign token: %v", err)
	}
	fmt.Println(signed)
}
