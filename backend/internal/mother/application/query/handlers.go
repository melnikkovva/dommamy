package query

import (
	"context"
)

type GetCourses struct {
	MotherID int
}

type GetCoursesHandler interface {
	Handle(ctx context.Context, q GetCourses) ([]CourseResultDTO, error)
}

func NewGetCoursesHandler(
	reads ReadModel,
	learnReader LearnStats,
) GetCoursesHandler {
	return &getCoursesHandler{
		reads:       reads,
		learnReader: learnReader,
	}
}

type getCoursesHandler struct {
	reads       ReadModel
	learnReader LearnStats
}

func (h *getCoursesHandler) Handle(ctx context.Context, q GetCourses) ([]CourseResultDTO, error) {
	view, err := h.reads.GetByID(ctx, q.MotherID)
	if err != nil {
		return nil, err
	}
	if view.LearnUserID == "" || h.learnReader == nil {
		return nil, nil
	}
	return h.learnReader.GetCourseResults(ctx, view.LearnUserID)
}
