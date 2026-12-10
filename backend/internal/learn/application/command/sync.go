package command

import (
	"context"
	"log"

	"backend/internal/learn/domain"
)

type SyncAll interface {
	SyncAll(ctx context.Context) error
}

type syncHandler struct {
	repo domain.WriteRepository
	api  domain.APIClient
}

func NewSyncHandler(repo domain.WriteRepository, api domain.APIClient) SyncAll {
	return &syncHandler{repo: repo, api: api}
}

func (h *syncHandler) SyncAll(ctx context.Context) error {
	learners, err := h.api.FetchAllLearnAccounts(ctx)
	if err != nil {
		return err
	}
	if err := h.repo.SaveLearners(ctx, learners); err != nil {
		return err
	}
	log.Printf("синхронизировано пользователей: %d", len(learners))

	results, err := h.api.FetchAllCourseResults(ctx)
	if err != nil {
		return err
	}
	if err := h.repo.SaveCourseResults(ctx, results); err != nil {
		return err
	}
	log.Printf("синхронизировано результатов обучения: %d", len(results))

	log.Println("Синхронизация успешно завершена")
	return nil
}
