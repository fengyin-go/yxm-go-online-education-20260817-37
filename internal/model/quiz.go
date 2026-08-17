package model

import (
	"strings"
	"time"
)

// Question 测验题目，Options 为选项列表，Answer 为正确选项下标。
type Question struct {
	Content string   `json:"content"`
	Options []string `json:"options"`
	Answer  int      `json:"answer"`
	Score   int      `json:"score"`
}

func (q Question) Clone() Question {
	cp := q
	if q.Options != nil {
		cp.Options = append([]string(nil), q.Options...)
	}
	return cp
}

func (q *Question) Validate() error {
	q.Content = strings.TrimSpace(q.Content)
	if q.Content == "" {
		return NewValidationError("content", "题目内容不能为空")
	}
	if len(q.Options) < 2 {
		return NewValidationError("options", "至少需要两个选项")
	}
	if q.Answer < 0 || q.Answer >= len(q.Options) {
		return NewValidationError("answer", "正确选项下标越界")
	}
	if q.Score <= 0 {
		return NewValidationError("score", "题目分值必须大于 0")
	}
	return nil
}

// Quiz 课程测验。
type Quiz struct {
	ID        string     `json:"id"`
	CourseID  string     `json:"course_id"`
	Title     string     `json:"title"`
	PassScore int        `json:"pass_score"`
	Questions []Question `json:"questions"`
	CreatedAt time.Time  `json:"created_at"`
}

func CloneQuestions(in []Question) []Question {
	if in == nil {
		return nil
	}
	out := make([]Question, len(in))
	for i := range in {
		out[i] = in[i].Clone()
	}
	return out
}

func (qz *Quiz) Clone() *Quiz {
	if qz == nil {
		return nil
	}
	cp := *qz
	cp.Questions = CloneQuestions(qz.Questions)
	return &cp
}

func (qz *Quiz) Validate() error {
	qz.Title = strings.TrimSpace(qz.Title)
	if qz.CourseID == "" {
		return NewValidationError("course_id", "课程不能为空")
	}
	if qz.Title == "" {
		return NewValidationError("title", "测验标题不能为空")
	}
	if len(qz.Questions) == 0 {
		return NewValidationError("questions", "测验至少需要一道题目")
	}
	total := 0
	for i := range qz.Questions {
		if err := qz.Questions[i].Validate(); err != nil {
			return err
		}
		total += qz.Questions[i].Score
	}
	if qz.PassScore <= 0 || qz.PassScore > total {
		return NewValidationError("pass_score", "及格分必须大于 0 且不超过总分")
	}
	return nil
}

// TotalScore 返回测验总分。
func (qz *Quiz) TotalScore() int {
	total := 0
	for _, q := range qz.Questions {
		total += q.Score
	}
	return total
}
