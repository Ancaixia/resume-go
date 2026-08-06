# resume-cli

基于 Go 的 AI 简历解析与 JD 匹配评分命令行工具。读取本地 PDF 简历，调用大模型提取结构化信息，并支持将简历与岗位描述（JD）进行匹配打分。

无需 API Key 也能通过 `--mock` 模式完整演示全部功能。

---

## 项目简介

`resume-cli` 提供三个子命令：

| 命令 | 作用 |
| --- | --- |
| `parse`   | 读取本地 PDF 简历并提取纯文本内容（含完整异常处理） |
| `extract` | 调用 AI 模型，从简历中抽取结构化信息（姓名/电话/邮箱/城市/教育经历/技能） |
| `score`   | 输入简历 + JD 文件，调用 AI 进行匹配评分（0-100），输出评分理由与面试问题 |

设计目标：**零外部依赖运行时**（仅标准库 + 少量纯 Go 库）、**错误提示清晰**、**终端友好 JSON 输出**、**可测试**。

---

## 技术选型

- **语言**：Go 1.24+（标准库 `flag` / `net/http` / `encoding/json` 实现 CLI 与 HTTP，无需第三方 CLI 框架）
- **PDF 文本提取**：[`github.com/ledongthuc/pdf`](https://github.com/ledongthuc/pdf) —— 尊重 PDF 内置的 ToUnicode CMap，能够正确提取中文等非拉丁文本
- **示例 PDF 生成**：[`github.com/signintech/gopdf`](https://github.com/signintech/gopdf) —— 生成带 ToUnicode 的 PDF，保证抽取往返一致
- **AI 接口**：兼容 OpenAI Chat Completions 协议（`/v1/chat/completions`），可通过环境变量指向任意兼容服务（如 Azure OpenAI、本地 Ollama、通义/DeepSeek 等 OpenAI 兼容网关）
- **Mock 引擎**：内置确定性假数据，无需网络与 API Key 即可演示
- **JSON 容错**：自动剥离 Markdown 代码块、提取首个 `{...}`、清理尾部逗号、修正单引号 JSON 等常见大模型输出瑕疵

---

## 环境变量配置

| 变量 | 说明 | 默认值 |
| --- | --- | --- |
| `OPENAI_API_KEY` | 大模型 API Key（必填，**除非使用 `--mock`**） | 空 |
| `OPENAI_BASE_URL` | API 基地址 | `https://api.openai.com/v1` |
| `OPENAI_MODEL`    | 模型名称 | `gpt-4o-mini` |

示例（Linux/macOS）：

```bash
export OPENAI_API_KEY="sk-xxxx"
export OPENAI_BASE_URL="https://api.openai.com/v1"
export OPENAI_MODEL="gpt-4o-mini"
```

指向兼容服务（例如本地 Ollama）只需修改基地址与模型名：

```bash
export OPENAI_BASE_URL="http://localhost:11434/v1"
export OPENAI_MODEL="qwen2.5:7b"
export OPENAI_API_KEY="ollama"   # Ollama 不校验 key，任意非空值即可
```

---

## 安装方式

### 方式一：从源码编译（推荐）

```bash
git clone <repo-url> && cd resume-go

# Linux / macOS / Git Bash（产物为 ./bin/resume-cli）
go build -o bin/resume-cli .

# Windows（cmd / PowerShell）—— 必须显式带 .exe，否则产物无扩展名无法直接运行
go build -o bin/resume-cli.exe .

# 或（仅 Linux / macOS / WSL，需安装 make；Windows 下也会自动加 .exe 后缀）
make build
```

> 平台说明：`make` 在 Linux / macOS / WSL 中原生可用；Windows 原生（cmd / PowerShell）及部分 Git Bash 环境默认未自带 `make`。任意平台都可直接使用上方及下文的 `go build` / `go run` / `go test` 命令，效果与各 `make` 目标完全一致，无需安装额外工具。
>
> **Windows 运行二进制**：`go build` 在 Windows 上产物为 `bin/resume-cli.exe`。在 cmd / PowerShell 中从当前目录运行需加 `.\` 前缀并带 `.exe`，例如 `.\bin\resume-cli.exe parse .\samples\resume.pdf`。Linux / macOS / Git Bash 可省略 `.exe` 与 `.\`，直接用 `./bin/resume-cli`。

### 方式二：生成示例文件（可选）

```bash
make samples        # 生成 ./samples/resume.pdf 与 ./samples/jd.txt
# 或
go run ./cmd/gen-samples -out ./samples
```

### 方式三：Docker

```bash
make docker         # 构建镜像 resume-cli
docker run --rm resume-cli --help
```

---

## CLI 命令说明

全局参数（适用于所有子命令）：

| 参数 | 说明 |
| --- | --- |
| `--output <path>` / `-o` | 将结果保存到文件（`parse` 保存为文本，`extract`/`score` 保存为 JSON） |
| `--mock` | 使用内置 mock AI 引擎（无需 API Key，适合演示） |
| `--verbose` / `-v` | 向 stderr 输出处理过程日志 |
| `--help` / `-h` | 显示帮助信息 |

> **Windows 用户**：本节命令中的 `resume-cli` 在本机请替换为 `resume-cli.exe`，且从当前目录运行时需加 `.\` 前缀（例如 `.\bin\resume-cli.exe parse .\samples\resume.pdf`）。Linux / macOS / Git Bash 无需改动。

### 1. parse —— 提取 PDF 文本

```bash
resume-cli parse ./resume.pdf [--output text.txt] [--verbose]
```

将 PDF 中的文本原样打印到终端。对以下异常有专门提示：

- 文件不存在
- 文件不是 PDF（缺少 `%PDF-` 头）
- PDF 无法读取或解析（损坏/加密）
- PDF 文本为空（可能为扫描件，需先 OCR）

### 2. extract —— AI 结构化提取

```bash
./bin/resume-cli extract ./resume.pdf [--output resume.json] [--mock] [--verbose]
```

输出示例：

```json
{
  "name": "张三",
  "phone": "13800138000",
  "email": "zhangsan@example.com",
  "city": "深圳",
  "education": [
    { "school": "清华大学", "major": "计算机科学与技术", "degree": "本科", "graduation_time": "2018-07" },
    { "school": "北京大学", "major": "软件工程", "degree": "硕士", "graduation_time": "2021-07" }
  ],
  "skills": ["Go", "Python", "Kubernetes", "PostgreSQL", "Redis", "Docker"]
}
```

要求：AI 必须返回 JSON；工具会对返回结果做结构校验（必填字段、类型），并对常见 JSON 格式错误做自动修复；AI 调用失败时给出清晰错误。

### 3. score —— JD 匹配评分

```bash
resume-cli score ./resume.pdf --jd ./jd.txt [--output score.json] [--mock] [--verbose]
```

输出示例：

```json
{
  "overall_score": 82,
  "skill_score": 88,
  "experience_score": 80,
  "education_score": 75,
  "comment": "候选人具备较好的全栈开发基础，技能与岗位要求较匹配，但缺少明确的大模型应用经验。",
  "interview_questions": [
    "请介绍一个你主导过的全栈项目。",
    "你是否有调用大模型 API 的实际经验？"
  ]
}
```

- 评分范围 0-100（含四个维度分 + 总分）
- 必须包含简要理由（`comment`）与面试问题（`interview_questions`）
- 对 JD 文件不存在、JD 为空等做基础错误处理

---

## 示例输入和输出

> **Windows 提示**：本节的 `./bin/resume-cli` 请替换为 `.\bin\resume-cli.exe`（注意 `.exe` 与 `.\` 前缀）。

项目自带示例文件（运行 `make samples` 生成）：

- `samples/resume.pdf` —— 一份中文示例简历
- `samples/jd.txt` —— 一份后端开发岗位描述

一键演示全部命令（mock 模式，无需 Key）：

```bash
make demo
# 等价于：
./bin/resume-cli parse   ./samples/resume.pdf
./bin/resume-cli extract ./samples/resume.pdf --mock
./bin/resume-cli score   ./samples/resume.pdf --jd ./samples/jd.txt --mock
```

真实调用（需配置环境变量）：

```bash
export OPENAI_API_KEY="sk-xxxx"
./bin/resume-cli extract ./my_resume.pdf --output my_resume.json
./bin/resume-cli score   ./my_resume.pdf --jd ./job.txt --output score.json
```

---

## 已实现功能

- [x] 读取本地 PDF 并提取文本
- [x] 四类异常错误处理（文件不存在 / 非 PDF / 不可读 / 文本为空）
- [x] AI 结构化提取，结果 JSON 化并做基础校验
- [x] AI 调用失败清晰报错（含环境变量提示）
- [x] JD 匹配评分（0-100，含维度分、理由、面试问题）
- [x] JD 文件基础错误处理（不存在 / 为空）
- [x] 清晰命令参数 + `--help`
- [x] 终端友好的格式化 JSON 输出
- [x] 至少 1-2 个测试（mock AI + PDF 异常处理 + JSON 修复）
- [x] `--output` 保存结果
- [x] `--mock` 离线演示模式
- [x] 大模型返回 JSON 常见错误自动修复
- [x] `--verbose` 简单日志输出
- [x] `Makefile` 与 `Dockerfile`
- [x] `README.md`（含上述全部章节）

---

## 项目结构

```
resume-go/
├── main.go                  # 程序入口，分发子命令
├── Makefile                 # 常用构建/测试/演示任务
├── Dockerfile               # 多阶段构建，scratch 运行
├── go.mod / go.sum
├── README.md
├── cmd/
│   └── gen-samples/         # 示例文件生成工具
├── internal/
│   ├── pdf/                 # PDF 读取 + 分类错误处理
│   │   ├── pdf.go
│   │   └── pdf_test.go
│   ├── ai/                  # AI 客户端 / mock / JSON 修复 / 校验
│   │   ├── ai.go
│   │   ├── ai_types.go
│   │   ├── json_repair.go
│   │   ├── mock.go
│   │   └── ai_test.go
│   ├── cli/                 # 命令行解析、子命令、帮助、错误提示
│   │   ├── cli.go
│   │   ├── subcommands.go
│   │   ├── help.go
│   │   └── cli_test.go
│   └── sample/              # 确定性示例数据（含内嵌子集字体）
│       ├── sample.go
│       └── fonts/msyh.subset.ttf
├── samples/                 # 生成的示例 resume.pdf / jd.txt
└── tools/subset_font.py     # 重新生成子集字体
```

---

## 已知问题或未完成内容

- **扫描件/图片型 PDF**：纯图片简历无文本层，提取会触发 `ErrEmptyText`。此类简历需先用 OCR 工具（如 `tesseract`）转为文本 PDF，或使用带 OCR 的模型服务。
- **加密/权限受限 PDF**：受密码保护的 PDF 当前会被归类为“无法读取”。后续可加入密码参数支持。
- **多栏/复杂排版**：文本按坐标重排为行，极少数复杂多栏排版可能出现行序错乱，通常不影响大模型抽取关键信息。
- **评分一致性**：`--mock` 为确定性假数据，仅用于演示；真实评分质量取决于所选用模型与提示词，生产环境建议人工复核或加入评分校准。
- **字体子集**：示例字体为「微软雅黑」子集，仅含示例用到的字形；如需更换示例文案，请运行 `python tools/subset_font.py` 重新生成（需要本机存在 `C:/Windows/Fonts/msyh.ttc` 与 `fonttools`）。

---

## 测试

```bash
make test          # go test ./...
```

覆盖内容：

- `internal/ai`：mock 提取/评分、JSON 自动修复（代码块 / 前后缀文本 / 尾部逗号 / 单引号）、缺失 Key 报错、结构校验。
- `internal/pdf`：文件不存在、非 PDF、真实 PDF 文本提取。
- `internal/cli`：`parse`/`extract`/`score` 端到端（mock）、缺失文件报错、缺失 Key 报错、帮助命令。
