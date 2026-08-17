package store

import (
	"sync"

	"edu/internal/model"
)

// MemoryStore 基于内存的 Store 实现，使用读写锁保证并发安全。
type MemoryStore struct {
	mu           sync.RWMutex
	categories   map[string]*model.Category
	instructors  map[string]*model.Instructor
	courses      map[string]*model.Course
	chapters     map[string]*model.Chapter
	enrollments  map[string]*model.Enrollment
	progresses   map[string]*model.Progress
	reviews      map[string]*model.Review
	certificates map[string]*model.Certificate
	favorites    map[string]*model.Favorite
	quizzes      map[string]*model.Quiz
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		categories:   make(map[string]*model.Category),
		instructors:  make(map[string]*model.Instructor),
		courses:      make(map[string]*model.Course),
		chapters:     make(map[string]*model.Chapter),
		enrollments:  make(map[string]*model.Enrollment),
		progresses:   make(map[string]*model.Progress),
		reviews:      make(map[string]*model.Review),
		certificates: make(map[string]*model.Certificate),
		favorites:    make(map[string]*model.Favorite),
		quizzes:      make(map[string]*model.Quiz),
	}
}

var _ Store = (*MemoryStore)(nil)
