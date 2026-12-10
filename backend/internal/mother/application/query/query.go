package query

import (
	"context"
	"time"
)

type CourseStatsDTO struct {
	TotalCourses      int     `json:"total_courses"`
	CompletedCourses  int     `json:"completed_courses"`
	InProgressCourses int     `json:"in_progress_courses"`
	AverageProgress   float64 `json:"average_progress"`
	TotalTimeSpent    int     `json:"total_time_spent"`
}

type CourseResultDTO struct {
	CourseID         string   `json:"course_id"`
	NameCourse       string   `json:"name_course"`
	AccesDate        string   `json:"access_date"`
	DueDate          *string  `json:"due_date,omitempty"`
	CompletionDate   *string  `json:"completion_date,omitempty"`
	TimeSpent        int      `json:"time_spent"`
	Duration         int      `json:"duration"`
	CompletionStatus string   `json:"completion_status"`
	Progress         float64  `json:"progress"`
	AwardedScore     *float64 `json:"awarded_score,omitempty"`
	IsOverdue        bool     `json:"is_overdue"`
	ViewsCount       int      `json:"views_count"`
}

type MotherView struct {
	ID            int             `json:"id"`
	FirstName     string          `json:"first_name"`
	LastName      string          `json:"last_name"`
	Phone         string          `json:"phone"`
	Email         string          `json:"email"`
	LearnUserID   string          `json:"learn_user_id"`
	PhotoURL      string          `json:"photo_url,omitempty"`
	CreatedAt     time.Time       `json:"created_at"`
	ProfileStatus string          `json:"profile_status"`
	MotherStatus  string          `json:"mother_status"`
	CourseStats   *CourseStatsDTO `json:"course_stats,omitempty"`
}

type MotherFilter struct {
	Q             string
	Phone         string
	ProfileStatus string
	MotherStatus  string
}

type LearnStats interface {
	GetCourseStats(ctx context.Context, learnUserID string) (CourseStatsDTO, error)
	GetCourseResults(ctx context.Context, learnUserID string) ([]CourseResultDTO, error)
}

type ReadModel interface {
	GetByID(ctx context.Context, id int) (MotherView, error)
	Search(ctx context.Context, f MotherFilter) ([]MotherView, error)
	Exists(ctx context.Context, id int) (bool, error)
}

type MotherRef struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
}

type MotherListReader interface {
	GetAllMothers(ctx context.Context) ([]MotherRef, error)
}
