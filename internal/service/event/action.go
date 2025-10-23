package event

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"eventCalendar/internal/event"
)

const dateFormat = "2006-01-02"

func (e *EventService) CreateEvent(request event.CreateEventRequest) (event.EventResponse, error) {
	if request.UserID == "" {
		return event.EventResponse{}, event.ErrRequestUserRequired
	}

	if request.Date.ToTime().IsZero() {
		return event.EventResponse{}, event.ErrRequestDateRequired
	}

	if request.Text == "" {
		return event.EventResponse{}, event.ErrRequestTextRequired
	}

	eventID, err := e.EventStorage.CreateEvent(request.UserID, request.Date.ToTime(), request.Text)
	if err != nil {
		return event.EventResponse{}, err
	}

	return event.EventResponse{
		ID:     eventID,
		UserID: request.UserID,
		Text:   request.Text,
		Date:   request.Date.ToTime().Format(dateFormat),
	}, nil
}

func (e *EventService) UpdateEvent(request event.UpdateEventRequest) (event.EventResponse, error) {
	if request.ID == uuid.Nil {
		return event.EventResponse{}, event.ErrRequestEventIDRequired
	}
	if request.UserID == "" {
		return event.EventResponse{}, event.ErrRequestUserRequired
	}

	if request.Date.ToTime().IsZero() {
		return event.EventResponse{}, event.ErrRequestDateRequired
	}

	if request.Text == "" {
		return event.EventResponse{}, event.ErrRequestTextRequired
	}

	if err := e.EventStorage.UpdateEvent(request.UserID, request.Date.ToTime(), request.ID, request.Text); err != nil {
		return event.EventResponse{}, err
	}

	return event.EventResponse{
		ID:     request.ID,
		UserID: request.UserID,
		Text:   request.Text,
		Date:   request.Date.ToTime().Format(dateFormat),
	}, nil
}

func (e *EventService) DeleteEvent(request event.DeleteEventRequest) error {
	if request.ID == uuid.Nil {
		return event.ErrRequestEventIDRequired
	}
	if request.UserID == "" {
		return event.ErrRequestUserRequired
	}

	if request.Date.ToTime().IsZero() {
		return event.ErrRequestDateRequired
	}

	if err := e.EventStorage.DeleteEvent(request.UserID, request.Date.ToTime(), request.ID); err != nil {
		return err
	}

	return nil
}

func (e *EventService) FetchDayEvent(userID string, date time.Time) ([]event.FetchEventResponse, error) {
	if userID == "" {
		return nil, event.ErrRequestUserRequired
	}

	if date.IsZero() {
		return nil, event.ErrRequestDateRequired
	}

	events, err := e.EventStorage.GetEventsForDay(userID, date)
	if err != nil {
		if errors.Is(err, event.ErrEventNotFound) {
			return nil, nil
		}
		return nil, err
	}

	result := make([]event.FetchEventResponse, 0, len(events))
	for _, eventData := range events {
		result = append(result, event.FetchEventResponse{
			ID:     eventData.ID,
			UserID: eventData.UserID,
			Text:   eventData.Text,
			Date:   eventData.Date.Format(dateFormat),
		})
	}

	return result, nil
}

func (e *EventService) FetchWeekEvent(userID string,
	date time.Time) ([]event.FetchEventResponse, error) {
	if userID == "" {
		return nil, event.ErrRequestUserRequired
	}

	if date.IsZero() {
		return nil, event.ErrRequestDateRequired
	}

	events, err := e.EventStorage.GetEventsForWeek(userID, date)
	if err != nil {
		if errors.Is(err, event.ErrEventNotFound) {
			return nil, nil
		}
		return nil, err
	}
	result := make([]event.FetchEventResponse, 0, len(events))
	for _, eventData := range events {
		result = append(result, event.FetchEventResponse{
			ID:     eventData.ID,
			UserID: eventData.UserID,
			Text:   eventData.Text,
			Date:   eventData.Date.Format(dateFormat),
		})
	}

	return result, nil
}

func (e *EventService) FetchMonthEvent(userID string,
	date time.Time) ([]event.FetchEventResponse, error) {
	if userID == "" {
		return nil, event.ErrRequestUserRequired
	}

	if date.IsZero() {
		return nil, event.ErrRequestDateRequired
	}

	events, err := e.EventStorage.GetEventsForMonth(userID, date)
	if err != nil {
		if errors.Is(err, event.ErrEventNotFound) {
			return nil, nil
		}
		return nil, err
	}

	result := make([]event.FetchEventResponse, 0, len(events))
	for _, eventData := range events {
		result = append(result, event.FetchEventResponse{
			ID:     eventData.ID,
			UserID: eventData.UserID,
			Text:   eventData.Text,
			Date:   eventData.Date.Format(dateFormat),
		})
	}

	return result, nil
}
