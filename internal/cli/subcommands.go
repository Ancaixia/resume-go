package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/example/resume-cli/internal/pdf"
)

// runParse implements: resume-cli parse <pdf>
func runParse(args []string, stdout, stderr io.Writer) int {
	opts, positional := parseCommonFlags(args)
	if wantsHelp(positional) {
		printParseHelp(stderr)
		return 0
	}
	if len(positional) < 1 {
		fmt.Fprintln(stderr, "用法: resume-cli parse <pdf-file> [--output result.txt] [--verbose]")
		return 2
	}
	path := positional[0]
	log := &logger{out: stderr, enable: opts.Verbose}
	log.log("正在读取 PDF: %s", path)

	text, err := pdf.ReadText(path)
	if err != nil {
		return handlePDFError(stderr, err)
	}
	log.log("成功提取文本，长度 %d 字符", len(text))

	if opts.Output != "" {
		if err := os.WriteFile(opts.Output, []byte(text), 0o644); err != nil {
			fmt.Fprintf(stderr, "错误：无法写入输出文件 %s: %v\n", opts.Output, err)
			return 1
		}
		fmt.Fprintf(stdout, "✓ 提取的文本已保存到: %s\n\n", opts.Output)
	}
	// Print text to stdout for quick terminal viewing.
	fmt.Fprintln(stdout, "────────────── 提取的简历文本 ──────────────")
	fmt.Fprintln(stdout, text)
	fmt.Fprintln(stdout, "────────────────────────────────────────────")
	return 0
}

// runExtract implements: resume-cli extract <pdf>
func runExtract(args []string, stdout, stderr io.Writer) int {
	opts, positional := parseCommonFlags(args)
	if wantsHelp(positional) {
		printExtractHelp(stderr)
		return 0
	}
	if len(positional) < 1 {
		fmt.Fprintln(stderr, "用法: resume-cli extract <pdf-file> [--output result.json] [--mock] [--verbose]")
		return 2
	}
	path := positional[0]
	log := &logger{out: stderr, enable: opts.Verbose}
	log.log("正在读取 PDF: %s", path)

	text, err := pdf.ReadText(path)
	if err != nil {
		return handlePDFError(stderr, err)
	}
	log.log("文本提取完成，准备调用 AI 模型")

	client, ok := newClient(stderr, opts)
	if !ok {
		return 1
	}
	if opts.Mock {
		log.log("使用 --mock 模式（无需 API Key）")
	}

	resume, err := client.Extract(context.Background(), text)
	if err != nil {
		return handleAIError(stderr, err)
	}
	log.log("AI 解析完成并通过校验")
	return handleWrite(stdout, stderr, opts, resume)
}

// runScore implements: resume-cli score <pdf> --jd <jd-file>
func runScore(args []string, stdout, stderr io.Writer) int {
	opts, positional := parseCommonFlags(args)
	if wantsHelp(positional) {
		printScoreHelp(stderr)
		return 0
	}
	if len(positional) < 1 {
		fmt.Fprintln(stderr, "用法: resume-cli score <pdf-file> --jd <jd-file> [--output result.json] [--mock] [--verbose]")
		return 2
	}
	path := positional[0]

	jdPath := opts.JD
	if jdPath == "" {
		// Fallback: scan raw args for --jd <value>.
		jdPath = extractJDPath(args)
	}
	if jdPath == "" {
		fmt.Fprintln(stderr, "错误：缺少岗位描述文件。请使用 --jd <jd-file> 指定。")
		printScoreHelp(stderr)
		return 2
	}

	log := &logger{out: stderr, enable: opts.Verbose}
	log.log("正在读取简历 PDF: %s", path)
	text, err := pdf.ReadText(path)
	if err != nil {
		return handlePDFError(stderr, err)
	}

	log.log("正在读取岗位描述: %s", jdPath)
	jdText, err := readJD(jdPath)
	if err != nil {
		return handleJDError(stderr, jdPath, err)
	}
	log.log("岗位描述读取完成，长度 %d 字符", len(jdText))

	client, ok := newClient(stderr, opts)
	if !ok {
		return 1
	}
	if opts.Mock {
		log.log("使用 --mock 模式（无需 API Key）")
	}

	score, err := client.Score(context.Background(), text, jdText)
	if err != nil {
		return handleAIError(stderr, err)
	}
	log.log("AI 评分完成并通过校验")
	return handleWrite(stdout, stderr, opts, score)
}

// helper:jdPath is stored on Options via a small extension method.

// handleWrite marshals v to JSON and writes it out (stdout + optional file).
func handleWrite(stdout, stderr io.Writer, opts Options, v interface{}) int {
	if err := writeResult(stdout, opts, v); err != nil {
		fmt.Fprintf(stderr, "错误：输出结果失败: %v\n", err)
		return 1
	}
	return 0
}

func wantsHelp(args []string) bool {
	for _, a := range args {
		if a == "--help" || a == "-h" {
			return true
		}
	}
	return false
}

// extractJDPath scans raw args for --jd <value> because parseCommonFlags drops
// unknown long flags; we keep it simple and just search for the pair.
func extractJDPath(args []string) string {
	for i := 0; i < len(args); i++ {
		if args[i] == "--jd" || args[i] == "-jd" {
			if i+1 < len(args) {
				return args[i+1]
			}
		}
	}
	return ""
}

// readJD reads a JD text file with basic error handling.
func readJD(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// handleJDError prints friendly errors for JD file issues.
func handleJDError(stderr io.Writer, path string, err error) int {
	msg := fmt.Sprintf("错误：无法读取岗位描述文件 %s。\n  → %v", path, err)
	if strings.TrimSpace(err.Error()) != "" && os.IsNotExist(err) {
		msg = fmt.Sprintf("错误：岗位描述文件不存在: %s\n  请检查 --jd 参数指向的文件路径。", path)
	}
	fmt.Fprintln(stderr, msg)
	return 1
}
