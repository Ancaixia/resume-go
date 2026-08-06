// Package pdf provides local PDF text extraction with clear, categorized
// error handling for the common failure modes a resume CLI will hit.
//
// It uses github.com/ledongthuc/pdf, which honours the ToUnicode CMaps that
// real-world resume PDFs (Word/WPS exports, etc.) embed — so Chinese and other
// non-Latin text extracts correctly.
package pdf

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ledongthuc/pdf"
)

// Errors returned by this package. Callers can use errors.Is to detect the
// specific failure category and show a tailored message to the user.
var (
	ErrFileNotFound = errors.New("file does not exist")
	ErrNotPDF       = errors.New("file is not a PDF (missing %PDF header)")
	ErrUnreadable   = errors.New("PDF could not be read or parsed")
	ErrEmptyText    = errors.New("no text content found in PDF")
)

// maxHeaderBytes is the number of bytes we read to validate the PDF magic.
const maxHeaderBytes = 1024

// ReadText extracts all text from a local PDF file.
//
// It performs four checks, each mapped to a distinct error:
//   - file not found       -> ErrFileNotFound
//   - not a PDF            -> ErrNotPDF
//   - cannot be read       -> ErrUnreadable
//   - extracted text empty -> ErrEmptyText
func ReadText(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("%w: %s", ErrFileNotFound, path)
		}
		return "", fmt.Errorf("%w: stat failed: %v", ErrUnreadable, err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("%w: path is a directory, not a file", ErrFileNotFound)
	}

	// Validate the PDF magic header (%PDF-) before parsing.
	if err := validatePDFHeader(path); err != nil {
		return "", err
	}

	text, err := extractWithLedongthuc(path)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnreadable, err)
	}

	text = strings.TrimSpace(text)
	if text == "" {
		return "", fmt.Errorf("%w: the PDF appears to contain only images or scanned pages", ErrEmptyText)
	}
	return text, nil
}

// validatePDFHeader confirms the file starts with the %PDF- magic sequence.
// Some generators place the header a few bytes in (binary preamble), so we
// scan up to maxHeaderBytes for the signature.
func validatePDFHeader(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("%w: cannot open: %v", ErrUnreadable, err)
	}
	defer f.Close()

	buf := make([]byte, maxHeaderBytes)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return fmt.Errorf("%w: cannot read header: %v", ErrUnreadable, err)
	}
	if n == 0 {
		return fmt.Errorf("%w: file is empty", ErrNotPDF)
	}
	if !strings.Contains(string(buf[:n]), "%PDF-") {
		return fmt.Errorf("%w: %s", ErrNotPDF, path)
	}
	return nil
}

// extractWithLedongthuc reads text content from every page. ledongthuc/pdf
// returns the file handle from Open; we ensure it is closed to avoid leaking
// OS handles (which would otherwise block temp-dir cleanup on Windows).
func extractWithLedongthuc(path string) (string, error) {
	f, reader, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	if f != nil {
		defer f.Close()
	}

	var sb strings.Builder
	numPages := reader.NumPage()
	for i := 1; i <= numPages; i++ {
		page := reader.Page(i)
		content, err := page.GetPlainText(nil)
		if err != nil {
			// One bad page shouldn't abort the whole resume.
			continue
		}
		if strings.TrimSpace(content) != "" {
			sb.WriteString(content)
			sb.WriteString("\n")
		}
	}
	return sb.String(), nil
}
