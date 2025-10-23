package event

import "time"

type Service interface {
	CreateEvent(request CreateEventRequest) (EventResponse, error)
	UpdateEvent(request UpdateEventRequest) (EventResponse, error)
	DeleteEvent(request DeleteEventRequest) error
	FetchDayEvent(userID string, date time.Time) ([]FetchEventResponse, error)
	FetchWeekEvent(userID string, date time.Time) ([]FetchEventResponse, error)
	FetchMonthEvent(userID string, date time.Time) ([]FetchEventResponse, error)
}
