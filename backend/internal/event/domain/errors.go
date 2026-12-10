package domain

import "errors"

var (
	ErrNotFound         = errors.New("event not found")
	ErrTitle            = errors.New("specify the title")
	ErrLimit            = errors.New("the limit cannot be negative")
	ErrNoMother         = errors.New("there is no such mother")
	ErrMotherNotFound   = errors.New("mother not found")
	ErrAlreadyJoined    = errors.New("the mother is already registered")
	ErrFull             = errors.New("no free places")
	ErrNotRegistered    = errors.New("the mother is not registered")
	ErrInvalidStatus    = errors.New("unknown status")
	ErrInvalidEventTime = errors.New("event end must be after its start")
	ErrWrongEventStage  = errors.New("this action is not available at this event stage")
	ErrCallNoteTooLong  = errors.New("call note is too long")
	ErrEmptyUpdate      = errors.New("no participation changes provided")
)
