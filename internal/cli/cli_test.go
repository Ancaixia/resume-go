package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/example/resume-cli/internal/sample"
)

// runCommand is a small helper that captures stdout/stderr and exit code.
func runCommand(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(args, &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

func sampleResume(t *testing.T) string {
	t.Helper()
	data, err := sample.BuildResumePDF()
	if err != nil {
		t.Fatalf("build sample pdf: %v", err)
	}
	p := filepath.Join(t.TempDir(), "resume.pdf")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestRunParse verifies the parse subcommand extracts text from a real PDF.
func TestRunParse(t *testing.T) {
	path := sampleResume(t)
	stdout, stderr, code := runCommand(t, "parse", path, "--mock")
	if code != 0 {
		t.Fatalf("parse exit=%d stderr=%s", code, stderr)
	}
	if !strings.Contains(stdout, "张三") {
		t.Errorf("parse output should contain candidate name, got:\n%s", stdout)
	}
}

// TestRunExtractMock verifies extract returns valid JSON in mock mode.
func TestRunExtractMock(t *testing.T) {
	path := sampleResume(t)
	stdout, stderr, code := runCommand(t, "extract", path, "--mock")
	if code != 0 {
		t.Fatalf("extract exit=%d stderr=%s", code, stderr)
	}
	var r map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &r); err != nil {
		t.Fatalf("extract output is not JSON: %v\n%s", err, stdout)
	}
	if r["name"] == nil {
		t.Errorf("expected name field in extract output")
	}
}

// TestRunScoreMock verifies score returns valid scoring JSON in mock mode.
func TestRunScoreMock(t *testing.T) {
	path := sampleResume(t)
	jd := filepath.Join(t.TempDir(), "jd.txt")
	if err := os.WriteFile(jd, []byte(sample.JDText), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := runCommand(t, "score", path, "--jd", jd, "--mock")
	if code != 0 {
		t.Fatalf("score exit=%d stderr=%s", code, stderr)
	}
	var s map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &s); err != nil {
		t.Fatalf("score output is not JSON: %v\n%s", err, stdout)
	}
	for _, k := range []string{"overall_score", "skill_score", "experience_score", "education_score", "comment", "interview_questions"} {
		if _, ok := s[k]; !ok {
			t.Errorf("score output missing key %q", k)
		}
	}
}

// TestRunParseMissingFile verifies the file-not-found error path.
func TestRunParseMissingFile(t *testing.T) {
	_, stderr, code := runCommand(t, "parse", "does-not-exist.pdf")
	if code == 0 {
		t.Fatal("expected non-zero exit for missing file")
	}
	if !strings.Contains(stderr, "文件不存在") {
		t.Errorf("expected friendly '文件不存在' message, got:\n%s", stderr)
	}
}

// TestRunExtractMissingKey verifies a clear error when no key and no mock.
func TestRunExtractMissingKey(t *testing.T) {
	path := sampleResume(t)
	t.Setenv("OPENAI_API_KEY", "")
	_, stderr, code := runCommand(t, "extract", path)
	if code == 0 {
		t.Fatal("expected non-zero exit when API key missing and no --mock")
	}
	if !strings.Contains(stderr, "OPENAI_API_KEY") {
		t.Errorf("expected hint about OPENAI_API_KEY, got:\n%s", stderr)
	}
}

// TestRunHelp verifies --help returns a non-error exit.
func TestRunHelp(t *testing.T) {
	_, _, code := runCommand(t, "--help")
	if code != 0 {
		t.Fatalf("help should exit 0, got %d", code)
	}
}
