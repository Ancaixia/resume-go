package ai

import (
	"context"
	"fmt"
)

// Education is a single education entry in a resume.
type Education struct {
	School         string `json:"school"`
	Major          string `json:"major"`
	Degree         string `json:"degree"`
	GraduationTime string `json:"graduation_time"`
}

// Resume is the structured representation extracted from a resume PDF.
type Resume struct {
	Name      string      `json:"name"`
	Phone     string      `json:"phone"`
	Email     string      `json:"email"`
	City      string      `json:"city"`
	Education []Education `json:"education"`
	Skills    []string    `json:"skills"`
}

// Score is the JD-matching result.
type Score struct {
	OverallScore       int      `json:"overall_score"`
	SkillScore         int      `json:"skill_score"`
	ExperienceScore    int      `json:"experience_score"`
	EducationScore     int      `json:"education_score"`
	Comment            string   `json:"comment"`
	InterviewQuestions []string `json:"interview_questions"`
}

const (
	extractSystem = "你是一个简历解析助手。请从给定的简历文本中抽取结构化信息，只输出一个 JSON 对象，不要包含任何额外解释或 Markdown 代码块。字段要求：name(姓名), phone(电话), email(邮箱), city(所在城市), education(数组，每项含 school/major/degree/graduation_time), skills(字符串数组)。如果某项缺失，使用空字符串或空数组。"
	scoreSystem   = "你是一个资深招聘顾问。请根据候选人的简历文本和岗位描述，给出一个匹配评分（0-100 的整数）并输出 JSON。字段要求：overall_score, skill_score, experience_score, education_score(均为0-100整数), comment(中文简要理由), interview_questions(2-4条中文面试问题数组)。只输出 JSON，不要包含额外解释或 Markdown 代码块。"
)

// Validate checks that required fields exist and values are sane.
func (r *Resume) Validate() error {
	if r.Name == "" {
		return fmt.Errorf("%w: missing required field 'name'", ErrInvalidJSON)
	}
	if len(r.Education) > 0 {
		for i, e := range r.Education {
			if e.School == "" && e.Major == "" && e.Degree == "" {
				return fmt.Errorf("%w: education[%d] has no usable fields", ErrInvalidJSON, i)
			}
		}
	}
	if r.Skills == nil {
		r.Skills = []string{}
	}
	if r.Education == nil {
		r.Education = []Education{}
	}
	return nil
}

// Validate checks the score ranges are within 0-100 and required text exists.
func (s *Score) Validate() error {
	for _, v := range []struct {
		label string
		val   int
	}{
		{"overall_score", s.OverallScore},
		{"skill_score", s.SkillScore},
		{"experience_score", s.ExperienceScore},
		{"education_score", s.EducationScore},
	} {
		if v.val < 0 || v.val > 100 {
			return fmt.Errorf("%w: %s=%d out of range 0-100", ErrInvalidJSON, v.label, v.val)
		}
	}
	if s.Comment == "" {
		return fmt.Errorf("%w: missing field 'comment'", ErrInvalidJSON)
	}
	if len(s.InterviewQuestions) == 0 {
		return fmt.Errorf("%w: 'interview_questions' must not be empty", ErrInvalidJSON)
	}
	return nil
}

// Extract calls the model to parse a resume's text into a Resume struct.
func (c *Client) Extract(ctx context.Context, resumeText string) (*Resume, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	raw, err := c.chat(ctx, extractSystem, resumeText)
	if err != nil {
		return nil, err
	}
	cleaned := ExtractJSON(raw)
	var r Resume
	if err := jsonUnmarshalStrict([]byte(cleaned), &r); err != nil {
		return nil, fmt.Errorf("%w: %v (raw=%q)", ErrInvalidJSON, err, truncate(raw, 200))
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return &r, nil
}

// Score calls the model to rate a resume against a job description.
func (c *Client) Score(ctx context.Context, resumeText, jdText string) (*Score, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	user := fmt.Sprintf("【岗位描述】\n%s\n\n【候选人简历】\n%s", jdText, resumeText)
	raw, err := c.chat(ctx, scoreSystem, user)
	if err != nil {
		return nil, err
	}
	cleaned := ExtractJSON(raw)
	var s Score
	if err := jsonUnmarshalStrict([]byte(cleaned), &s); err != nil {
		return nil, fmt.Errorf("%w: %v (raw=%q)", ErrInvalidJSON, err, truncate(raw, 200))
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return &s, nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
