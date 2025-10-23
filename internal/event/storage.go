package event

import (
	"time"

	"github.com/google/uuid"
)

type Reader interface {
	GetEventsForDay(userID string, date time.Time) ([]Event, error)
	GetEventsForWeek(userID string, currentDate time.Time) ([]Event, error)
	GetEventsForMonth(userID string, currentDate time.Time) ([]Event, error)
}

type Writer interface {
	CreateEvent(userID string, date time.Time, text string) (uuid.UUID, error)
	UpdateEvent(userID string, date time.Time, eventID uuid.UUID, text string) error
	DeleteEvent(userID string, date time.Time, eventID uuid.UUID) error
}
type Storage interface {
	Reader
	Writer
}
