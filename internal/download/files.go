package download

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func FilenameHintFromHeaders(h http.Header) string {
	cd := h.Get("Content-Disposition")
	if cd == "" {
		return ""
	}

	_, params, err := mime.ParseMediaType(cd)
	if err != nil {
		return ""
	}

	name := strings.TrimSpace(params["filename"])
	if name == "" {
		return ""
	}

	// Avoid path traversal / weirdness.
	name = filepath.Base(name)
	name = strings.TrimSpace(name)
	if name == "." || name == string(filepath.Separator) || name == "" {
		return ""
	}
	return name
}

func WriteResponseBodyToTimestampedFile(dir string, originalFilename string, body io.Reader) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", fmt.Errorf("output dir is empty")
	}
	if strings.TrimSpace(originalFilename) == "" {
		return "", fmt.Errorf("filename is empty")
	}

	base := filepath.Base(originalFilename)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)

	ts := time.Now().Format("20060102-150405")
	candidate := fmt.Sprintf("%s-%s%s", stem, ts, ext)

	full := filepath.Join(dir, candidate)
	for i := 2; fileExists(full); i++ {
		candidate = fmt.Sprintf("%s-%s-%d%s", stem, ts, i, ext)
		full = filepath.Join(dir, candidate)
	}

	f, err := os.Create(full)
	if err != nil {
		return "", fmt.Errorf("failed to create file %q: %w", full, err)
	}
	defer func() {
		_ = f.Close()
	}()

	if _, err := io.Copy(f, body); err != nil {
		return "", fmt.Errorf("failed to write file %q: %w", full, err)
	}

	return full, nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
