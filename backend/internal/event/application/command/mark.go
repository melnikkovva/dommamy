package command

import (
	"context"
	"strings"
	"time"

	"backend/internal/event/domain"
)

type Mark struct {
	EventID          int
	MotherID         int
	CallStatus       string
	AttendanceStatus string
	CallNote         *string
}

type MarkHandler interface {
	Handle(ctx context.Context, cmd Mark) error
}

func NewMarkHandler(uow UnitOfWork) MarkHandler {
	return &markHandler{uow: uow}
}

type markHandler struct {
	uow UnitOfWork
}

func (h *markHandler) Handle(ctx context.Context, cmd Mark) error {
	if cmd.CallStatus == "" && cmd.AttendanceStatus == "" {
		return domain.ErrEmptyUpdate
	}
	if cmd.CallStatus != "" && cmd.AttendanceStatus != "" {
		return domain.ErrInvalidStatus
	}
	callStatus := domain.CallStatus(cmd.CallStatus)
	attendanceStatus := domain.AttendanceStatus(cmd.AttendanceStatus)
	if cmd.CallStatus != "" && !callStatus.Valid() {
		return domain.ErrInvalidStatus
	}
	if cmd.AttendanceStatus != "" && !attendanceStatus.Valid() {
		return domain.ErrInvalidStatus
	}
	if cmd.CallNote != nil {
		note := strings.TrimSpace(*cmd.CallNote)
		if len([]rune(note)) > 500 {
			return domain.ErrCallNoteTooLong
		}
		cmd.CallNote = &note
	}

	return h.uow.Do(ctx, func(ctx context.Context, repo domain.Repository) error {
		event, err := repo.ByIDForUpdate(ctx, cmd.EventID)
		if err != nil {
			return err
		}

		current, err := repo.GetParticipant(ctx, cmd.EventID, cmd.MotherID)
		if err != nil {
			return err
		}

		if cmd.CallStatus != "" {
			if !event.CanUpdateCall(time.Now()) {
				return domain.ErrWrongEventStage
			}
			if callStatus == domain.CallComing && current.CallStatus != domain.CallComing && event.MaxPeople() > 0 {
				count, err := repo.CountConfirmedParticipants(ctx, cmd.EventID)
				if err != nil {
					return err
				}
				if err := event.EnsureHasPlace(count); err != nil {
					return err
				}
			}
			return repo.SetCallStatus(ctx, cmd.EventID, cmd.MotherID, callStatus, cmd.CallNote)
		}

		if !event.CanMarkAttendance(time.Now()) {
			return domain.ErrWrongEventStage
		}
		return repo.SetAttendanceStatus(ctx, cmd.EventID, cmd.MotherID, attendanceStatus)
	})
}
