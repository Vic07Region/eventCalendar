package event

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID     uuid.UUID
	UserID string
	Text   string
	Date   time.Time
}
