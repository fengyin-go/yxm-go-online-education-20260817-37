// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"edu/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// 分类
	CreateCategory(c *model.Category) error
	GetCategory(id string) (*model.Category, error)
	GetCategoryByName(name string) (*model.Category, error)
	ListCategories() []*model.Category
	UpdateCategory(c *model.Category) error
	DeleteCategory(id string) error

	// 讲师
	CreateInstructor(i *model.Instructor) error
	GetInstructor(id string) (*model.Instructor, error)
	ListInstructors() []*model.Instructor
	UpdateInstructor(i *model.Instructor) error
	DeleteInstructor(id string) error

	// 课程
	CreateCourse(c *model.Course) error
	GetCourse(id string) (*model.Course, error)
	GetCourseByTitle(title string) (*model.Course, error)
	ListCourses() []*model.Course
	UpdateCourse(c *model.Course) error
	DeleteCourse(id string) error

	// 章节
	CreateChapter(ch *model.Chapter) error
	GetChapter(id string) (*model.Chapter, error)
	ListChapters() []*model.Chapter
	ListChaptersByCourse(courseID string) []*model.Chapter
	UpdateChapter(ch *model.Chapter) error
	DeleteChapter(id string) error

	// 报名
	CreateEnrollment(e *model.Enrollment) error
	GetEnrollment(id string) (*model.Enrollment, error)
	ListEnrollments() []*model.Enrollment
	ListEnrollmentsByUserCourse(userID, courseID string) []*model.Enrollment
	UpdateEnrollment(e *model.Enrollment) error
	DeleteEnrollment(id string) error

	// 学习进度
	CreateProgress(p *model.Progress) error
	GetProgress(id string) (*model.Progress, error)
	ListProgress() []*model.Progress
	UpdateProgress(p *model.Progress) error
	DeleteProgress(id string) error

	// 评价
	CreateReview(r *model.Review) error
	GetReview(id string) (*model.Review, error)
	ListReviews() []*model.Review
	DeleteReview(id string) error

	// 证书
	CreateCertificate(c *model.Certificate) error
	GetCertificate(id string) (*model.Certificate, error)
	ListCertificates() []*model.Certificate

	// 收藏
	CreateFavorite(f *model.Favorite) error
	GetFavorite(id string) (*model.Favorite, error)
	ListFavorites() []*model.Favorite
	DeleteFavorite(id string) error

	// 测验
	CreateQuiz(q *model.Quiz) error
	GetQuiz(id string) (*model.Quiz, error)
	ListQuizzes() []*model.Quiz
	ListQuizzesByCourse(courseID string) []*model.Quiz
	DeleteQuiz(id string) error
}
