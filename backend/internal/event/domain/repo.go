package domain

import "context"

type Repository interface {
	Add(ctx context.Context, e Event) (id int, err error)
	ByID(ctx context.Context, id int) (Event, error)
	ByIDForUpdate(ctx context.Context, id int) (Event, error)
	CountConfirmedParticipants(ctx context.Context, eventID int) (int, error)
	AddParticipant(ctx context.Context, eventID int, motherID int) error
	HasParticipation(ctx context.Context, eventID int, motherID int) (bool, error)
	GetParticipant(ctx context.Context, eventID int, motherID int) (ParticipantSnapshot, error)
	SetCallStatus(ctx context.Context, eventID int, motherID int, status CallStatus, note *string) error
	SetAttendanceStatus(ctx context.Context, eventID int, motherID int, status AttendanceStatus) error
}

type ParticipantSnapshot struct {
	MotherID         int
	CallStatus       CallStatus
	AttendanceStatus AttendanceStatus
	CallNote         string
}

type EventType struct {
	ID   int
	Name string
}
