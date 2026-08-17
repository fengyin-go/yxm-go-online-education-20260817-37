package service

import (
	"testing"

	"edu/internal/model"
)

func TestQuizQuestionSlicesAreIsolated(t *testing.T) {
	s, course := setupCourse(t)
	questions := []model.Question{{
		Content: "Go slice 共享底层数组时会怎样?",
		Options: []string{
			"互不影响",
			"可能互相污染",
			"一定 panic",
		},
		Answer: 1,
		Score:  10,
	}}

	q, err := s.CreateQuiz(model.Quiz{
		CourseID:  course.ID,
		Title:     "切片测验",
		PassScore: 10,
		Questions: questions,
	})
	if err != nil {
		t.Fatalf("create quiz: %v", err)
	}
	questions[0].Options[1] = "被调用方污染"

	got, err := s.GetQuiz(q.ID)
	if err != nil {
		t.Fatalf("get quiz: %v", err)
	}
	if got.Questions[0].Options[1] != "可能互相污染" {
		t.Fatalf("stored option = %q, want original", got.Questions[0].Options[1])
	}

	got.Questions[0].Options[1] = "被返回值污染"
	again, err := s.GetQuiz(q.ID)
	if err != nil {
		t.Fatalf("get quiz again: %v", err)
	}
	if again.Questions[0].Options[1] != "可能互相污染" {
		t.Fatalf("returned quiz mutation leaked: %q", again.Questions[0].Options[1])
	}
}
