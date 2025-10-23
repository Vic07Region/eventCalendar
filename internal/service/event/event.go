package event

import "eventCalendar/internal/event"

type EventService struct {
	EventStorage event.Storage
}

func NewEventService(eventStorage event.Storage) *EventService {
	return &EventService{
		EventStorage: eventStorage,
	}
}
