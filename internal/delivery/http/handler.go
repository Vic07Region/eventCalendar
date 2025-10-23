package http

import (
	"eventCalendar/internal/event"
)

type Handler struct {
	eventService event.Service
}

func NewHandler(eventService event.Service) *Handler {
	return &Handler{
		eventService: eventService,
	}
}
