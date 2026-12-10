package command

import (
	"context"
	"time"

	"backend/internal/event/domain"
)

type Register struct {
	EventID  int
	MotherID int
}

type RegisterHandler interface {
	Handle(ctx context.Context, cmd Register) error
}

func NewRegisterHandler(uow UnitOfWork, mothers MotherDirectory) RegisterHandler {
	return &registerHandler{uow: uow, mothers: mothers}
}

type registerHandler struct {
	uow     UnitOfWork
	mothers MotherDirectory
}

func (h *registerHandler) Handle(ctx context.Context, cmd Register) error {
	ok, err := h.mothers.Exists(ctx, cmd.MotherID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrMotherNotFound
	}

	return h.uow.Do(ctx, func(ctx context.Context, repo domain.Repository) error {
		event, err := repo.ByIDForUpdate(ctx, cmd.EventID)
		if err != nil {
			return err
		}
		if !event.CanUpdateCall(time.Now()) {
			return domain.ErrWrongEventStage
		}

		return repo.AddParticipant(ctx, cmd.EventID, cmd.MotherID)
	})
}
