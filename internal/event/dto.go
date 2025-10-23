package event

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

const dateLayout = "2006-01-02"

type CreateEventRequest struct {
	UserID string   `json:"user_id"`
	Date   DateOnly `json:"date"`
	Text   string   `json:"text"`
}

type EventResponse struct {
	ID     uuid.UUID `json:"id"`
	UserID string    `json:"user_id"`
	Text   string    `json:"text"`
	Date   string    `json:"date"`
}

type UpdateEventRequest struct {
	ID     uuid.UUID `json:"id"`
	UserID string    `json:"user_id"`
	Text   string    `json:"text"`
	Date   DateOnly  `json:"date"`
}

type DeleteEventRequest struct {
	ID     uuid.UUID `json:"id"`
	UserID string    `json:"user_id"`
	Date   DateOnly  `json:"date"`
}

type FetchEventResponse struct {
	ID     uuid.UUID `json:"id"`
	UserID string    `json:"user_id"`
	Text   string    `json:"text"`
	Date   string    `json:"date"`
}

type DateOnly time.Time

func (d *DateOnly) UnmarshalJSON(b []byte) error {
	s := string(b)
	if len(s) < 2 {
		return fmt.Errorf("invalid date format")
	}
	s = s[1 : len(s)-1]

	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return fmt.Errorf("invalid date format, expected YYYY-MM-DD: %w", err)
	}
	*d = DateOnly(t)
	return nil
}

func (d DateOnly) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, time.Time(d).Format(dateLayout))), nil
}

func (d DateOnly) ToTime() time.Time {
	return time.Time(d)
}
