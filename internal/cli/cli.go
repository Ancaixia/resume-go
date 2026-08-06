// Package cli implements the resume-cli command-line interface. It uses only
// the standard library (flag + custom help) to keep dependencies minimal.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/example/resume-cli/internal/ai"
	"github.com/example/resume-cli/internal/pdf"
)

// Options holds global, cross-command flags.
type Options struct {
	Output  string // --output path to save JSON result
	JD      string // --jd path to the job-description file (score command)
	Mock    bool   // --mock use the built-in mock AI engine
	Verbose bool   // --verbose enable informational logging
}

// logger writes to stderr when verbose is on.
type logger struct {
	out    io.Writer
	enable bool
}

func (l *logger) log(format string, args ...interface{}) {
	if l == nil || !l.enable {
		return
	}
	fmt.Fprintf(l.out, "• "+format+"\n", args...)
}

// Run is the entry point dispatched from main.go. It parses argv (excluding
// program name), finds the subcommand, and executes it.
func Run(argv []string, stdout, stderr io.Writer) int {
	if len(argv) == 0 {
		printRootHelp(stderr)
		return 2
	}

	cmd := argv[0]
	args := argv[1:]

	switch cmd {
	case "parse":
		return runParse(args, stdout, stderr)
	case "extract":
		return runExtract(args, stdout, stderr)
	case "score":
		return runScore(args, stdout, stderr)
	case "help", "--help", "-h":
		printRootHelp(stderr)
		return 0
	case "--version", "-v":
		fmt.Fprintln(stdout, "resume-cli v1.0.0")
		return 0
	default:
		fmt.Fprintf(stderr, "未知命令: %s\n\n", cmd)
		printRootHelp(stderr)
		return 2
	}
}

// parseCommonFlags extracts --output/--mock/--verbose shared by commands.
// It returns the remaining positional args. We use a manual scan to keep the
// help output uniform and dependency-free.
func parseCommonFlags(args []string) (Options, []string) {
	var opts Options
	var positional []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--output" || a == "-o":
			if i+1 < len(args) {
				opts.Output = args[i+1]
				i++
			}
		case a == "--mock":
			opts.Mock = true
		case a == "--jd" || a == "-jd":
			if i+1 < len(args) {
				opts.JD = args[i+1]
				i++
			}
		case a == "--verbose" || a == "-v":
			opts.Verbose = true
		case a == "--help" || a == "-h":
			positional = append(positional, "--help")
		default:
			positional = append(positional, a)
		}
	}
	return opts, positional
}

// writeResult prints JSON to stdout (indented for readability) and, when
// opts.Output is set, also writes it to the given file.
func writeResult(stdout io.Writer, opts Options, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, string(data))
	if opts.Output != "" {
		if err := os.WriteFile(opts.Output, data, 0o644); err != nil {
			return fmt.Errorf("无法写入输出文件 %s: %w", opts.Output, err)
		}
		fmt.Fprintf(stdout, "\n✓ 结果已保存到: %s\n", opts.Output)
	}
	return nil
}

// handlePDFError maps a pdf error to a friendly terminal message.
func handlePDFError(stderr io.Writer, err error) int {
	var msg string
	switch {
	case errors.Is(err, pdf.ErrFileNotFound):
		msg = "错误：文件不存在。请检查路径是否正确。\n  → " + err.Error()
	case errors.Is(err, pdf.ErrNotPDF):
		msg = "错误：文件不是 PDF。请确保传入的是 .pdf 文件。\n  → " + err.Error()
	case errors.Is(err, pdf.ErrUnreadable):
		msg = "错误：PDF 无法读取或解析（可能已损坏或加密）。\n  → " + err.Error()
	case errors.Is(err, pdf.ErrEmptyText):
		msg = "错误：PDF 文本为空。该简历可能是扫描件/图片，请使用 OCR 工具预处理。\n  → " + err.Error()
	default:
		msg = "错误：读取 PDF 失败。\n  → " + err.Error()
	}
	fmt.Fprintln(stderr, msg)
	return 1
}

// handleAIError maps an ai error to a friendly terminal message.
func handleAIError(stderr io.Writer, err error) int {
	var msg string
	switch {
	case errors.Is(err, ai.ErrMissingAPIKey):
		msg = "错误：未配置 AI API Key。\n  请设置环境变量 OPENAI_API_KEY，或使用 --mock 模式进行演示。\n  → " + err.Error()
	case errors.Is(err, ai.ErrRequestFailed):
		msg = "错误：AI 模型调用失败。\n  请检查网络、API Key、OPENAI_BASE_URL 与 OPENAI_MODEL 是否正确。\n  → " + err.Error()
	case errors.Is(err, ai.ErrInvalidJSON):
		msg = "错误：AI 返回结果校验失败，无法解析为有效 JSON。\n  可重试，或检查模型是否稳定返回 JSON；本工具已尝试自动修复常见格式错误。\n  → " + err.Error()
	default:
		msg = "错误：AI 处理失败。\n  → " + err.Error()
	}
	fmt.Fprintln(stderr, msg)
	return 1
}

// newClient builds an AI client or prints the missing-key error and returns
// (client, ok). ok=false means the caller should abort.
func newClient(stderr io.Writer, opts Options) (*ai.Client, bool) {
	client, err := ai.NewClient(opts.Mock)
	if err != nil {
		handleAIError(stderr, err)
		return nil, false
	}
	return client, true
}
