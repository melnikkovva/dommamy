package adapter

import (
	"context"

	learndomain "backend/internal/learn/domain"
	motherquery "backend/internal/mother/application/query"
)

type MotherDirectory struct {
	reads ReadModel
}

type ReadModel interface {
	Exists(ctx context.Context, id int) (bool, error)
}

func NewMotherDirectory(reads ReadModel) *MotherDirectory {
	return &MotherDirectory{reads: reads}
}

func (d *MotherDirectory) Exists(ctx context.Context, id int) (bool, error) {
	return d.reads.Exists(ctx, id)
}

type LearnStatsAdapter struct {
	reads LearnStatsReads
}

type LearnStatsReads interface {
	GetCourseStats(ctx context.Context, learnUserID string) (*learndomain.CourseStats, error)
	GetCourseResults(ctx context.Context, learnUserID string) ([]learndomain.CourseResult, error)
}

func NewLearnStatsAdapter(reads LearnStatsReads) *LearnStatsAdapter {
	return &LearnStatsAdapter{reads: reads}
}

func (a *LearnStatsAdapter) GetCourseStats(ctx context.Context, learnUserID string) (motherquery.CourseStatsDTO, error) {
	stats, err := a.reads.GetCourseStats(ctx, learnUserID)
	if err != nil {
		return motherquery.CourseStatsDTO{}, err
	}
	return motherquery.CourseStatsDTO{
		TotalCourses:      stats.TotalCourses,
		CompletedCourses:  stats.CompletedCourses,
		InProgressCourses: stats.InProgressCourses,
		AverageProgress:   stats.AverageProgress,
		TotalTimeSpent:    stats.TotalTimeSpent,
	}, nil
}

func (a *LearnStatsAdapter) GetCourseResults(ctx context.Context, learnUserID string) ([]motherquery.CourseResultDTO, error) {
	results, err := a.reads.GetCourseResults(ctx, learnUserID)
	if err != nil {
		return nil, err
	}
	dtos := make([]motherquery.CourseResultDTO, len(results))
	for i, r := range results {
		dtos[i] = motherquery.CourseResultDTO{
			CourseID:         r.CourseId,
			NameCourse:       r.NameCourse,
			AccesDate:        r.AccesDate.Format("2006-01-02T15:04"),
			TimeSpent:        r.TimeSpent,
			Duration:         r.Duration,
			CompletionStatus: r.CompletionStatus,
			Progress:         r.Progress,
			IsOverdue:        r.IsOverdue,
			ViewsCount:       r.ViewsCount,
		}
		if r.DueDate != nil {
			s := r.DueDate.Format("2006-01-02T15:04")
			dtos[i].DueDate = &s
		}
		if r.CompletionDate != nil {
			s := r.CompletionDate.Format("2006-01-02T15:04")
			dtos[i].CompletionDate = &s
		}
		if r.AwardedScore != nil {
			dtos[i].AwardedScore = r.AwardedScore
		}
	}
	return dtos, nil
}
