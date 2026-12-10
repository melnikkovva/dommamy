package child

import (
	"strings"
	"time"
)

type Child struct {
	Id         int
	MotherId   int
	FirstName  string
	LastName   string
	Patronymic string
	BirthDate  time.Time
	CreatedAt  time.Time
}

func AddNew(motherId int, firstName string, lastName string, patronymic string, birthDate time.Time, now time.Time) (*Child, error) {
	firstName = strings.TrimSpace(firstName)
	if firstName == "" {
		return nil, ErrorName
	}
	lastName = strings.TrimSpace(lastName)
	if lastName == "" {
		return nil, ErrorLastName
	}
	patronymic = strings.TrimSpace(patronymic)
	if birthDate.After(now) {
		return nil, ErrorBirth
	}
	return &Child{
		MotherId:   motherId,
		FirstName:  firstName,
		LastName:   lastName,
		Patronymic: patronymic,
		BirthDate:  birthDate,
		CreatedAt:  now,
	}, nil
}
