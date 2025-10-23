package event

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"

	"eventCalendar/internal/event"
	"eventCalendar/internal/event/mocks"
)

func TestEventService_CreateEvent_Success(t *testing.T) {
	mockStorage := new(mocks.Storage)
	svc := NewEventService(mockStorage)

	userID := "user123"
	text := "Meeting"
	date := time.Date(2025, 10, 23, 10, 0, 0, 0, time.UTC)
	eventID := uuid.New()

	req := event.CreateEventRequest{
		UserID: userID,
		Date:   event.DateOnly(date),
		Text:   text,
	}

	mockStorage.On("CreateEvent", userID, date, text).Return(eventID, nil)

	resp, err := svc.CreateEvent(req)
	assert.NoError(t, err)
	assert.Equal(t, eventID, resp.ID)
	assert.Equal(t, userID, resp.UserID)
	assert.Equal(t, text, resp.Text)
	assert.Equal(t, "2025-10-23", resp.Date)

	mockStorage.AssertExpectations(t)
}

func TestEventService_CreateEvent_InvalidRequest(t *testing.T) {
	mockStorage := new(mocks.Storage)
	svc := NewEventService(mockStorage)

	req := event.CreateEventRequest{
		UserID: "",
		Date:   event.DateOnly(time.Now()),
		Text:   "test",
	}

	_, err := svc.CreateEvent(req)
	assert.ErrorIs(t, err, event.ErrRequestUserRequired)
}

func TestEventService_DeleteEvent_NotFound(t *testing.T) {
	mockStorage := new(mocks.Storage)
	svc := NewEventService(mockStorage)

	eventID := uuid.New()
	userID := "user123"
	date := time.Now()

	req := event.DeleteEventRequest{
		ID:     eventID,
		UserID: userID,
		Date:   event.DateOnly(date),
	}

	mockStorage.On("DeleteEvent", userID, date, eventID).Return(event.ErrEventNotFound)

	err := svc.DeleteEvent(req)
	assert.ErrorIs(t, err, event.ErrEventNotFound)

	mockStorage.AssertExpectations(t)
}

func TestEventService_FetchDayEvent_NotFound_ReturnsEmpty(t *testing.T) {
	mockStorage := new(mocks.Storage)
	svc := NewEventService(mockStorage)

	userID := "user123"
	date := time.Now()

	mockStorage.On("GetEventsForDay", userID, date).Return([]event.Event(nil), event.ErrEventNotFound)

	events, err := svc.FetchDayEvent(userID, date)
	assert.NoError(t, err)
	assert.Empty(t, events)

	mockStorage.AssertExpectations(t)
}

func TestEventService_FetchDayEvent_Success(t *testing.T) {
	mockStorage := new(mocks.Storage)
	svc := NewEventService(mockStorage)

	userID := "user123"
	date := time.Date(2025, 10, 23, 0, 0, 0, 0, time.UTC)
	eventID := uuid.New()
	eventsInStorage := []event.Event{
		{
			ID:     eventID,
			UserID: userID,
			Text:   "Event 1",
			Date:   date,
		},
	}

	mockStorage.On("GetEventsForDay", userID, date).Return(eventsInStorage, nil)

	result, err := svc.FetchDayEvent(userID, date)
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, eventID, result[0].ID)
	assert.Equal(t, "Event 1", result[0].Text)
	assert.Equal(t, "2025-10-23", result[0].Date)

	mockStorage.AssertExpectations(t)
}

func TestEventService_FetchWeekEvent_NotFound_ReturnsEmpty(t *testing.T) {
	mockStorage := new(mocks.Storage)
	svc := NewEventService(mockStorage)

	userID := "user123"
	date := time.Now()

	mockStorage.On("GetEventsForWeek", userID, date).Return([]event.Event(nil), event.ErrEventNotFound)

	events, err := svc.FetchWeekEvent(userID, date)
	assert.NoError(t, err)
	assert.Empty(t, events)

	mockStorage.AssertExpectations(t)
}

func TestEventService_FetchWeekEvent_Success(t *testing.T) {
	mockStorage := new(mocks.Storage)
	svc := NewEventService(mockStorage)

	userID := "user123"
	date := time.Date(2025, 10, 23, 0, 0, 0, 0, time.UTC)
	eventID := uuid.New()
	eventsInStorage := []event.Event{
		{
			ID:     eventID,
			UserID: userID,
			Text:   "Event 1",
			Date:   date,
		},
	}

	mockStorage.On("GetEventsForWeek", userID, date).Return(eventsInStorage, nil)

	result, err := svc.FetchWeekEvent(userID, date)
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, eventID, result[0].ID)
	assert.Equal(t, "Event 1", result[0].Text)
	assert.Equal(t, "2025-10-23", result[0].Date)

	mockStorage.AssertExpectations(t)
}

func TestEventService_FetchMonthEvent_NotFound_ReturnsEmpty(t *testing.T) {
	mockStorage := new(mocks.Storage)
	svc := NewEventService(mockStorage)

	userID := "user123"
	date := time.Now()

	mockStorage.On("GetEventsForMonth", userID, date).Return([]event.Event(nil), event.ErrEventNotFound)

	events, err := svc.FetchMonthEvent(userID, date)
	assert.NoError(t, err)
	assert.Empty(t, events)

	mockStorage.AssertExpectations(t)
}

func TestEventService_FetchMonthEvent_Success(t *testing.T) {
	mockStorage := new(mocks.Storage)
	svc := NewEventService(mockStorage)

	userID := "user123"
	date := time.Date(2025, 10, 23, 0, 0, 0, 0, time.UTC)
	eventID := uuid.New()
	eventsInStorage := []event.Event{
		{
			ID:     eventID,
			UserID: userID,
			Text:   "Event 1",
			Date:   date,
		},
	}

	mockStorage.On("GetEventsForMonth", userID, date).Return(eventsInStorage, nil)

	result, err := svc.FetchMonthEvent(userID, date)
	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, eventID, result[0].ID)
	assert.Equal(t, "Event 1", result[0].Text)
	assert.Equal(t, "2025-10-23", result[0].Date)

	mockStorage.AssertExpectations(t)
}
