package pdf

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/example/resume-cli/internal/sample"
)

// TestReadText_FileNotFound expects a specific, typed error.
func TestReadText_FileNotFound(t *testing.T) {
	_, err := ReadText(filepath.Join(t.TempDir(), "nope.pdf"))
	if err == nil {
		t.Fatal("expected error for missing file")
	}
	if !errors.Is(err, ErrFileNotFound) {
		t.Errorf("expected ErrFileNotFound, got %v", err)
	}
}

// TestReadText_NotPDF expects ErrNotPDF for a plain text file.
func TestReadText_NotPDF(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte("hello, this is not a pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := ReadText(p)
	if err == nil {
		t.Fatal("expected error for non-PDF file")
	}
	if !errors.Is(err, ErrNotPDF) {
		t.Errorf("expected ErrNotPDF, got %v", err)
	}
}

// TestReadText_RealPDF exercises the happy path against a generated PDF.
// It uses the sample generator so it does not depend on a checked-in binary.
func TestReadText_RealPDF(t *testing.T) {
	// Generate a simple PDF in-memory using the same engine used by the
	// sample-data tool, then extract text from it.
	pdfBytes, err := sample.BuildResumePDF()
	if err != nil {
		t.Fatalf("failed to build sample pdf: %v", err)
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "resume.pdf")
	if err := os.WriteFile(p, pdfBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	text, err := ReadText(p)
	if err != nil {
		t.Fatalf("unexpected error reading real PDF: %v", err)
	}
	// The generated sample contains the candidate name.
	if !strings.Contains(text, "张三") {
		t.Errorf("expected extracted text to contain 张三, got:\n%s", text)
	}
}
