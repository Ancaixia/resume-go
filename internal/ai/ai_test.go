package ai

import (
	"context"
	"strings"
	"testing"
)

// TestMockExtract verifies the mock engine returns a valid, parseable Resume
// that passes validation — the core demo path without an API key.
func TestMockExtract(t *testing.T) {
	c := &Client{Mock: true}
	r, err := c.Extract(context.Background(), "张三 13800138000 zhangsan@example.com 深圳 清华大学 计算机")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Name == "" {
		t.Errorf("expected non-empty name, got %q", r.Name)
	}
	if err := r.Validate(); err != nil {
		t.Errorf("mock resume failed validation: %v", err)
	}
	if len(r.Skills) == 0 {
		t.Errorf("expected some skills, got none")
	}
}

// TestMockScore verifies the mock engine returns a valid Score in range.
func TestMockScore(t *testing.T) {
	c := &Client{Mock: true}
	s, err := c.Score(context.Background(), "候选人简历文本", "岗位描述文本")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := s.Validate(); err != nil {
		t.Errorf("mock score failed validation: %v", err)
	}
	for _, v := range []int{s.OverallScore, s.SkillScore, s.ExperienceScore, s.EducationScore} {
		if v < 0 || v > 100 {
			t.Errorf("score out of range: %d", v)
		}
	}
}

// TestExtractJSON_RepairsCommonErrors checks the JSON auto-repair handles the
// typical ways LLMs mangle JSON output.
func TestExtractJSON_RepairsCommonErrors(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string // a substring we expect to survive
	}{
		{
			name: "markdown fence",
			in:   "```json\n{\"name\":\"张三\",\"skills\":[\"Go\"]}\n```",
			want: `"name":"张三"`,
		},
		{
			name: "prose around json",
			in:   "好的，这是结果：\n{\"name\":\"李四\"}\n如有问题请告知。",
			want: `"name":"李四"`,
		},
		{
			name: "trailing comma",
			in:   `{"name":"王五", "skills":["Go","Rust",],}`,
			want: `"skills":["Go","Rust"]`,
		},
		{
			name: "single quotes",
			in:   `{'name':'赵六'}`,
			want: `"name":"赵六"`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractJSON(tc.in)
			if !strings.Contains(got, tc.want) {
				t.Errorf("ExtractJSON(%q) = %q, want substring %q", tc.in, got, tc.want)
			}
			// The repaired string must be parseable as JSON.
			if !jsonValid(got) {
				t.Errorf("repaired output is not valid JSON: %q", got)
			}
		})
	}
}

func jsonValid(s string) bool {
	var v interface{}
	return jsonUnmarshalStrict([]byte(s), &v) == nil
}

// TestNewClient_MissingKey ensures a clear error when no key and no mock.
func TestNewClient_MissingKey(t *testing.T) {
	t.Setenv(EnvAPIKey, "")
	_, err := NewClient(false)
	if err == nil {
		t.Fatal("expected error when API key missing and mock=false")
	}
	if !strings.Contains(err.Error(), "OPENAI_API_KEY") {
		t.Errorf("error message should mention OPENAI_API_KEY, got %q", err.Error())
	}
}

// TestResumeValidate catches a resume missing the required name field.
func TestResumeValidate(t *testing.T) {
	r := Resume{} // no name
	if err := r.Validate(); err == nil {
		t.Error("expected validation error for missing name")
	}
}

// TestScoreValidate catches out-of-range scores.
func TestScoreValidate(t *testing.T) {
	s := Score{OverallScore: 150, Comment: "x", InterviewQuestions: []string{"q"}}
	if err := s.Validate(); err == nil {
		t.Error("expected validation error for score > 100")
	}
}
