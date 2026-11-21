package media

import (
	"bytes"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"
)

// Attachment validates a downloadable file and returns its original bytes.
func Attachment(name string, data []byte) (Result, error) {
	if len(data) == 0 || len(data) > MaxInput {
		return Result{}, fmt.Errorf("attachments must contain between 1 byte and 20 MiB")
	}
	ext := strings.ToLower(path.Ext(name))
	var mime string
	var valid bool
	switch ext {
	case ".pdf":
		mime, valid = "application/pdf", bytes.HasPrefix(data, []byte("%PDF-"))
	case ".zip":
		mime = "application/zip"
		valid = bytes.HasPrefix(data, []byte("PK\x03\x04")) ||
			bytes.HasPrefix(data, []byte("PK\x05\x06"))
	case ".txt", ".csv":
		mime = "text/plain; charset=utf-8"
		if ext == ".csv" {
			mime = "text/csv; charset=utf-8"
		}
		valid = utf8.Valid(data) && bytes.IndexByte(data, 0) < 0
	default:
		return Result{}, fmt.Errorf("choose a PDF, TXT, CSV, or ZIP attachment")
	}
	if !valid {
		return Result{}, fmt.Errorf("attachment content does not match its %s extension", ext)
	}
	return Result{Data: data, Ext: ext, MIME: mime}, nil
}
