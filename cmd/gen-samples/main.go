// Command gen-samples writes the bundled demo assets (resume.pdf and jd.txt)
// into a target directory. Run it once after cloning so the examples in the
// README have real files to operate on.
//
// Usage:
//
//	go run ./cmd/gen-samples -out ./samples
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/example/resume-cli/internal/sample"
)

func main() {
	out := flag.String("out", "samples", "output directory for sample files")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "无法创建目录 %s: %v\n", *out, err)
		os.Exit(1)
	}
	if err := sample.WriteSampleFiles(*out); err != nil {
		fmt.Fprintf(os.Stderr, "生成示例文件失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("已生成示例文件:\n  %s/resume.pdf\n  %s/jd.txt\n", *out, *out)
}
