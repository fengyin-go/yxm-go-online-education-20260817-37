package service

import (
	"sort"
	"time"

	"edu/internal/model"
	"edu/pkg/idgen"
)

func (s *Service) CreateQuiz(input model.Quiz) (*model.Quiz, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCourse(input.CourseID); err != nil {
		return nil, err
	}
	// 深拷贝题目，断开与调用方传入切片底层数组的共享，
	// 避免调用方之后修改原题目选项时连带改动已保存的测验内容。
	q := (&model.Quiz{
		ID:        idgen.Hex(),
		CourseID:  input.CourseID,
		Title:     input.Title,
		PassScore: input.PassScore,
		Questions: input.Questions,
		CreatedAt: time.Now(),
	}).Clone()
	if err := s.store.CreateQuiz(q); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *Service) GetQuiz(id string) (*model.Quiz, error) {
	q, err := s.store.GetQuiz(id)
	if err != nil {
		return nil, err
	}
	// 返回深拷贝，避免调用方修改返回值时污染存储中的测验。
	return q.Clone(), nil
}

func (s *Service) ListQuizzes(courseID string, page, size int) ([]*model.Quiz, int, error) {
	var all []*model.Quiz
	if courseID != "" {
		all = s.store.ListQuizzesByCourse(courseID)
	} else {
		all = s.store.ListQuizzes()
	}
	sort.Slice(all, func(i, j int) bool { return all[i].CreatedAt.After(all[j].CreatedAt) })
	total := len(all)
	start := (page - 1) * size
	if start >= total {
		return []*model.Quiz{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return all[start:end], total, nil
}

func (s *Service) DeleteQuiz(id string) error {
	return s.store.DeleteQuiz(id)
}

// QuizResult 测验提交结果。
type QuizResult struct {
	QuizID     string `json:"quiz_id"`
	UserID     string `json:"user_id"`
	Score      int    `json:"score"`
	Total      int    `json:"total"`
	PassScore  int    `json:"pass_score"`
	Passed     bool   `json:"passed"`
	CorrectNum int    `json:"correct_num"`
}

// SubmitQuiz 提交测验答案并评分。
func (s *Service) SubmitQuiz(quizID, userID string, answers []int) (*QuizResult, error) {
	q, err := s.store.GetQuiz(quizID)
	if err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, model.NewValidationError("user_id", "用户不能为空")
	}
	if len(answers) != len(q.Questions) {
		return nil, model.NewValidationError("answers", "答案数量与题目数量不一致")
	}
	score := 0
	correct := 0
	for i, ans := range answers {
		if ans < 0 || ans >= len(q.Questions[i].Options) {
			return nil, model.NewValidationError("answers", "选项下标越界")
		}
		if ans == q.Questions[i].Answer {
			score += q.Questions[i].Score
			correct++
		}
	}
	return &QuizResult{
		QuizID:     quizID,
		UserID:     userID,
		Score:      score,
		Total:      q.TotalScore(),
		PassScore:  q.PassScore,
		Passed:     score >= q.PassScore,
		CorrectNum: correct,
	}, nil
}
