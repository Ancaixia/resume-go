package cli

import "io"

func printRootHelp(w io.Writer) {
	help := `resume-cli - 基于 AI 的简历解析与 JD 匹配评分工具

用法:
  resume-cli <command> [arguments]

命令:
  parse    读取本地 PDF 简历并提取纯文本内容
  extract  调用 AI 模型，从简历中抽取结构化信息
  score    输入简历 + 岗位描述，调用 AI 进行匹配评分（0-100）

全局参数:
  --output <path>   将结果保存到文件（parse 保存为文本，extract/score 保存为 JSON）
  --mock            使用内置 mock AI 引擎（无需 API Key，适合演示）
  --verbose, -v     输出处理过程日志到 stderr
  --help, -h        显示帮助信息

环境变量:
  OPENAI_API_KEY    你的 AI API Key（必填，除非使用 --mock）
  OPENAI_BASE_URL   API 基地址，默认 https://api.openai.com/v1
  OPENAI_MODEL      模型名称，默认 gpt-4o-mini

示例:
  resume-cli parse ./resume.pdf
  resume-cli extract ./resume.pdf --output resume.json --mock
  resume-cli score ./resume.pdf --jd ./jd.txt --mock

运行 "resume-cli <command> --help" 查看子命令详情。
`
	io.WriteString(w, help)
}

func printParseHelp(w io.Writer) {
	io.WriteString(w, `用法: resume-cli parse <pdf-file> [flags]

读取本地 PDF 简历文件并提取其中的纯文本内容。

参数:
  <pdf-file>   简历 PDF 文件路径

Flags:
  --output <path>   将提取的文本保存到文件
  --verbose, -v     输出处理日志
  --help, -h        显示本帮助

示例:
  resume-cli parse ./resume.pdf
  resume-cli parse ./resume.pdf --output text.txt
`)
}

func printExtractHelp(w io.Writer) {
	io.WriteString(w, `用法: resume-cli extract <pdf-file> [flags]

调用 AI 模型，从简历中抽取结构化信息（姓名、电话、邮箱、城市、教育经历、技能）。

参数:
  <pdf-file>   简历 PDF 文件路径

Flags:
  --output <path>   将结构化结果保存为 JSON 文件
  --mock            使用内置 mock AI 引擎（无需 API Key）
  --verbose, -v     输出处理日志
  --help, -h        显示本帮助

环境变量:
  OPENAI_API_KEY / OPENAI_BASE_URL / OPENAI_MODEL

示例:
  resume-cli extract ./resume.pdf --mock
  resume-cli extract ./resume.pdf --output resume.json
`)
}

func printScoreHelp(w io.Writer) {
	io.WriteString(w, `用法: resume-cli score <pdf-file> --jd <jd-file> [flags]

输入一份简历和一份岗位描述文件，调用 AI 进行匹配评分（0-100），输出 JSON。

参数:
  <pdf-file>   简历 PDF 文件路径

Flags:
  --jd <path>        岗位描述文本文件路径（必填）
  --output <path>    将评分结果保存为 JSON 文件
  --mock             使用内置 mock AI 引擎（无需 API Key）
  --verbose, -v      输出处理日志
  --help, -h         显示本帮助

示例:
  resume-cli score ./resume.pdf --jd ./jd.txt --mock
  resume-cli score ./resume.pdf --jd ./jd.txt --output score.json
`)
}
