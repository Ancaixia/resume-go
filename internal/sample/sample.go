// Package sample builds deterministic sample data (a resume PDF and a job
// description) used both by the bundled sample generator tool and by tests,
// so the demo assets never drift from what the tests expect.
package sample

import (
	"os"

	"github.com/signintech/gopdf"
)

// ResumeText is the plain-text content of the sample resume. It is also what
// gets embedded into the generated PDF (with line breaks preserved).
const ResumeText = `张三
电话：13800138000
邮箱：zhangsan@example.com
所在城市：深圳

教育经历
清华大学  计算机科学与技术  本科  2018-07
北京大学  软件工程  硕士  2021-07

技能
Go, Python, Kubernetes, PostgreSQL, Redis, Docker, gRPC, 微服务架构`

// JDText is a sample job description for a backend / full-stack engineer.
const JDText = `岗位：后端开发工程师（Go / 全栈方向）

职责：
- 负责核心业务系统的后端服务设计与开发
- 参与高并发、高可用系统的架构演进
- 与前端协作完成全栈功能交付

要求：
- 本科及以上学历，计算机相关专业
- 熟练使用 Go / Python，掌握微服务与容器化（Kubernetes/Docker）
- 熟悉 PostgreSQL/Redis 等存储与缓存技术
- 有大模型 API 调用或 LLM 应用经验者优先`

// BuildResumePDF renders ResumeText into a minimal single-page PDF using a
// glyph-subset CJK font (embedded via go:embed in fonts.go). gopdf emits a
// ToUnicode CMap that the extractor (ledongthuc/pdf) can resolve, so Chinese
// extracts correctly.
func BuildResumePDF() ([]byte, error) {
	pdfObj := gopdf.GoPdf{}
	pdfObj.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	pdfObj.AddPage()
	if err := pdfObj.AddTTFFontData("msyh", cjkFontTTF); err != nil {
		return nil, err
	}
	pdfObj.SetFont("msyh", "", 12)
	pdfObj.SetXY(20, 20)

	// Render each line as its own row to preserve the resume layout.
	y := 20.0
	for _, line := range splitLines(ResumeText) {
		pdfObj.SetXY(20, y)
		pdfObj.Cell(nil, line)
		y += 8
	}
	return pdfObj.GetBytesPdf(), nil
}

// WriteSampleFiles writes resume.pdf and jd.txt into dir.
func WriteSampleFiles(dir string) error {
	data, err := BuildResumePDF()
	if err != nil {
		return err
	}
	if err := os.WriteFile(dir+"/resume.pdf", data, 0o644); err != nil {
		return err
	}
	return os.WriteFile(dir+"/jd.txt", []byte(JDText), 0o644)
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	out = append(out, s[start:])
	return out
}
