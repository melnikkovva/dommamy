package mysql

import (
	"context"
	"database/sql"
	"errors"

	"backend/internal/learn/domain"
)

type ReadModel struct {
	db *sql.DB
}

func NewReadModel(db *sql.DB) *ReadModel {
	return &ReadModel{db: db}
}

func (r *ReadModel) GetCourseStats(ctx context.Context, learnUserID string) (*domain.CourseStats, error) {
	query := `
		SELECT 
			COUNT(*) as total_courses,
			COALESCE(SUM(CASE WHEN completion_status = 'completed' THEN 1 ELSE 0 END), 0) as completed_courses,
			COALESCE(SUM(CASE WHEN completion_status != 'completed' AND progress > 0 THEN 1 ELSE 0 END), 0) as in_progress_courses,
			COALESCE(AVG(progress), 0) as average_progress,
			COALESCE(SUM(time_spent), 0) as total_time_spent
		FROM lms_course_results
		WHERE user_id = ?
	`

	var stats domain.CourseStats
	err := r.db.QueryRowContext(ctx, query, learnUserID).Scan(
		&stats.TotalCourses,
		&stats.CompletedCourses,
		&stats.InProgressCourses,
		&stats.AverageProgress,
		&stats.TotalTimeSpent,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return &stats, nil
	}
	if err != nil {
		return nil, err
	}
	return &stats, nil
}

func (r *ReadModel) GetAllLearners(ctx context.Context) ([]domain.Learner, error) {
	query := `SELECT user_id, login, email, phone, first_name, last_name FROM lms_learners`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var learners []domain.Learner
	for rows.Next() {
		var l domain.Learner
		var login, email, phone sql.NullString
		err := rows.Scan(&l.UserId, &login, &email, &phone, &l.FirstName, &l.LastName)
		if err != nil {
			return nil, err
		}
		if login.Valid {
			l.Login = login.String
		}
		if email.Valid {
			l.Email = email.String
		}
		if phone.Valid {
			l.Phone = phone.String
		}
		learners = append(learners, l)
	}
	return learners, rows.Err()
}

func (r *ReadModel) GetCourseResults(ctx context.Context, learnUserID string) ([]domain.CourseResult, error) {
	query := `
		SELECT 
			user_id, course_id, course_title, access_date, due_date, 
			completion_date, time_spent, duration, completion_status, 
			progress, awarded_score, is_overdue, views_count
		FROM lms_course_results
		WHERE user_id = ?
		ORDER BY access_date DESC
	`

	rows, err := r.db.QueryContext(ctx, query, learnUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []domain.CourseResult
	for rows.Next() {
		var cr domain.CourseResult
		var dueDate, completionDate sql.NullTime
		var awardedScore sql.NullFloat64

		err := rows.Scan(
			&cr.UserId, &cr.CourseId, &cr.NameCourse, &cr.AccesDate,
			&dueDate, &completionDate, &cr.TimeSpent, &cr.Duration,
			&cr.CompletionStatus, &cr.Progress, &awardedScore,
			&cr.IsOverdue, &cr.ViewsCount,
		)
		if err != nil {
			return nil, err
		}

		if dueDate.Valid {
			t := dueDate.Time
			cr.DueDate = &t
		}
		if completionDate.Valid {
			t := completionDate.Time
			cr.CompletionDate = &t
		}
		if awardedScore.Valid {
			s := awardedScore.Float64
			cr.AwardedScore = &s
		}

		results = append(results, cr)
	}

	return results, rows.Err()
}
