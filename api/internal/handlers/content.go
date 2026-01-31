package handlers

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// readPageText 從 DataRoot/userID/pdfID/textPath 讀取頁面文字；檢查 path 安全（不含 ..）。
func readPageText(dataRoot string, userID uint, pdfID string, textPath string) (string, error) {
	if dataRoot == "" || pdfID == "" || textPath == "" {
		return "", nil
	}
	if strings.Contains(textPath, "..") || filepath.Clean(textPath) != textPath {
		return "", nil
	}
	dir := filepath.Join(dataRoot, strconv.FormatUint(uint64(userID), 10), pdfID)
	fullPath := filepath.Join(dir, textPath)
	rel, err := filepath.Rel(dir, fullPath)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", nil
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
