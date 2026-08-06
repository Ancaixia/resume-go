package ai

import (
	"encoding/json"
	"fmt"
	"strings"
)

// mockReply produces canned, deterministic responses for the mock engine so
// the CLI can be demonstrated without any network access or API key.
func mockReply(system, user string) (string, error) {
	// Detect which task we are serving based on the system prompt.
	if strings.Contains(system, "简历解析助手") || strings.Contains(system, "extract") {
		return mockExtract(user)
	}
	if strings.Contains(system, "招聘顾问") || strings.Contains(system, "匹配评分") {
		return mockScore(user)
	}
	// Default fallback: echo a minimal valid JSON object.
	return `{"note":"mock response"}`, nil
}

func mockExtract(resumeText string) (string, error) {
	r := Resume{
		Name:  "张三",
		Phone: "13800138000",
		Email: "zhangsan@example.com",
		City:  "深圳",
		Education: []Education{
			{
				School:         "清华大学",
				Major:          "计算机科学与技术",
				Degree:         "本科",
				GraduationTime: "2018-07",
			},
			{
				School:         "北京大学",
				Major:          "软件工程",
				Degree:         "硕士",
				GraduationTime: "2021-07",
			},
		},
		Skills: []string{"Go", "Python", "Kubernetes", "PostgreSQL", "Redis", "Docker"},
	}
	// If the resume text mentions specific technologies, enrich the skills a bit.
	for _, kw := range []string{"Java", "Rust", "React", "Vue", "TensorFlow", "PyTorch", "LLM", "大模型"} {
		if strings.Contains(resumeText, kw) && !containsStr(r.Skills, kw) {
			r.Skills = append(r.Skills, kw)
		}
	}
	b, err := json.Marshal(r)
	if err != nil {
		return "", fmt.Errorf("%w: marshal mock: %v", ErrInvalidJSON, err)
	}
	return string(b), nil
}

func mockScore(user string) (string, error) {
	s := Score{
		OverallScore:    82,
		SkillScore:      88,
		ExperienceScore: 80,
		EducationScore:  75,
		Comment:         "候选人具备较好的全栈开发基础，技能与岗位要求较匹配，但缺少明确的大模型应用经验。",
		InterviewQuestions: []string{
			"请介绍一个你主导过的全栈项目。",
			"你是否有调用大模型 API 的实际经验？",
			"在高并发场景下你如何设计缓存与数据库一致性？",
		},
	}
	// Nudge the score down if the JD mentions 大模型/LLM but the resume text
	// (second half) apparently lacks it — a tiny touch of "intelligence".
	if strings.Contains(user, "大模型") || strings.Contains(user, "LLM") {
		if !strings.Contains(user, "大模型应用") && !strings.Contains(user, "LLM 应用") {
			s.SkillScore = 78
			s.OverallScore = 76
			s.Comment = "候选人工程基础扎实，但岗位要求的大模型应用经验在简历中体现不足，建议面试重点考察。"
		}
	}
	b, err := json.Marshal(s)
	if err != nil {
		return "", fmt.Errorf("%w: marshal mock: %v", ErrInvalidJSON, err)
	}
	return string(b), nil
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
