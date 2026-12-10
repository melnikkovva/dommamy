package domain

import (
	"slices"
	"strings"
	"time"
)

type CallStatus string

const (
	CallNotCalled   CallStatus = "not_called"
	CallComing      CallStatus = "coming"
	CallNotComing   CallStatus = "not_coming"
	CallNoAnswer    CallStatus = "no_answer"
	CallNotRecorded CallStatus = "not_recorded"
)

func (s CallStatus) Valid() bool {
	return slices.Contains([]CallStatus{CallNotCalled, CallComing, CallNotComing, CallNoAnswer, CallNotRecorded}, s)
}

type AttendanceStatus string

const (
	AttendancePending AttendanceStatus = "pending"
	AttendanceCame    AttendanceStatus = "came"
	AttendanceAbsent  AttendanceStatus = "absent"
)

func (s AttendanceStatus) Valid() bool {
	return slices.Contains([]AttendanceStatus{AttendancePending, AttendanceCame, AttendanceAbsent}, s)
}

type Event struct {
	id        int
	typeID    int
	title     string
	startsAt  time.Time
	endsAt    time.Time
	place     string
	maxPeople int
}

func NewEvent(typeID int, title string, startsAt, endsAt time.Time, place string, maxPeople int) (Event, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Event{}, ErrTitle
	}
	if !endsAt.After(startsAt) {
		return Event{}, ErrInvalidEventTime
	}
	if maxPeople < 0 {
		return Event{}, ErrLimit
	}
	return Event{
		typeID:    typeID,
		title:     title,
		startsAt:  startsAt,
		endsAt:    endsAt,
		place:     strings.TrimSpace(place),
		maxPeople: maxPeople,
	}, nil
}

func (e Event) ID() int             { return e.id }
func (e Event) TypeID() int         { return e.typeID }
func (e Event) Title() string       { return e.title }
func (e Event) StartsAt() time.Time { return e.startsAt }
func (e Event) EndsAt() time.Time   { return e.endsAt }
func (e Event) Place() string       { return e.place }
func (e Event) MaxPeople() int      { return e.maxPeople }

func (e Event) EnsureHasPlace(confirmed int) error {
	if e.maxPeople > 0 && confirmed >= e.maxPeople {
		return ErrFull
	}
	return nil
}

func (e Event) CanUpdateCall(now time.Time) bool { return now.Before(e.startsAt) }

func (e Event) CanMarkAttendance(now time.Time) bool { return !now.Before(e.endsAt) }

type Snapshot struct {
	ID        int
	TypeID    int
	Title     string
	StartsAt  time.Time
	EndsAt    time.Time
	Place     string
	MaxPeople int
}

func Restore(s Snapshot) Event {
	return Event{
		id:        s.ID,
		typeID:    s.TypeID,
		title:     s.Title,
		startsAt:  s.StartsAt,
		endsAt:    s.EndsAt,
		place:     s.Place,
		maxPeople: s.MaxPeople,
	}
}

func (e Event) Snapshot() Snapshot {
	return Snapshot{
		ID:        e.id,
		TypeID:    e.typeID,
		Title:     e.title,
		StartsAt:  e.startsAt,
		EndsAt:    e.endsAt,
		Place:     e.place,
		MaxPeople: e.maxPeople,
	}
}
