package domain

import "context"

type WriteRepository interface {
	SaveLearners(ctx context.Context, learners []MotherLearnAccount) error
	SaveCourseResults(ctx context.Context, results []CourseResult) error
}

type ReadRepository interface {
	GetCourseStats(ctx context.Context, learnUserID string) (*CourseStats, error)
	GetCourseResults(ctx context.Context, learnUserID string) ([]CourseResult, error)
	GetAllLearners(ctx context.Context) ([]Learner, error)
}
