package storage

import (
	"time"

	"github.com/google/uuid"

	"eventCalendar/internal/event"
)

const dateFormat = "2006-01-02"

func (s *InMemoryStorage) CreateEvent(userID string, date time.Time, text string) (uuid.UUID, error) {
	if userID == "" {
		return uuid.UUID{}, event.ErrUserIDEmpty
	}

	dateString := date.Format(dateFormat)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[userID]; !ok {
		s.data[userID] = make(map[string][]event.Event)
	}
	eventID := uuid.New()
	eventData := event.Event{
		ID:     eventID,
		UserID: userID,
		Text:   text,
		Date:   date,
	}
	s.data[userID][dateString] = append(s.data[userID][dateString], eventData)

	return eventID, nil
}

func (s *InMemoryStorage) UpdateEvent(userID string, date time.Time, eventID uuid.UUID, text string) error {
	if userID == "" {
		return event.ErrUserIDEmpty
	}

	dateString := date.Format(dateFormat)
	s.mu.Lock()
	defer s.mu.Unlock()

	userDays, ok := s.data[userID]
	if !ok {
		return event.ErrUserNotFound
	}

	events, ok := userDays[dateString]
	if !ok {
		return event.ErrEventNotFound
	}

	for i, eventData := range events {
		if eventData.ID == eventID {
			s.data[userID][dateString][i].Text = text
			return nil
		}
	}
	return event.ErrEventNotFound
}

func (s *InMemoryStorage) DeleteEvent(userID string, date time.Time, eventID uuid.UUID) error {
	if userID == "" {
		return event.ErrUserIDEmpty
	}

	dateString := date.Format(dateFormat)
	s.mu.Lock()
	defer s.mu.Unlock()

	userDays, ok := s.data[userID]
	if !ok {
		return event.ErrUserNotFound
	}

	events, ok := userDays[dateString]
	if !ok {
		return event.ErrEventNotFound
	}

	for i, eventData := range events {
		if eventData.ID == eventID {
			lastIndex := len(events) - 1
			s.data[userID][dateString][i] = s.data[userID][dateString][lastIndex]
			s.data[userID][dateString][lastIndex] = event.Event{}
			s.data[userID][dateString] = s.data[userID][dateString][:lastIndex]

			if len(s.data[userID][dateString]) == 0 {
				delete(s.data[userID], dateString)
			}
			return nil
		}
	}
	return event.ErrEventNotFound
}

func (s *InMemoryStorage) GetEventsForDay(userID string, date time.Time) ([]event.Event, error) {
	if userID == "" {
		return nil, event.ErrUserIDEmpty
	}

	dateString := date.Format(dateFormat)
	s.mu.RLock()
	defer s.mu.RUnlock()

	userDays, ok := s.data[userID]
	if !ok {
		return nil, event.ErrUserNotFound
	}

	events, ok := userDays[dateString]
	if !ok {
		return nil, event.ErrEventNotFound
	}

	return events, nil
}

func (s *InMemoryStorage) GetEventsForWeek(userID string, currentDate time.Time) ([]event.Event, error) {
	if userID == "" {
		return nil, event.ErrUserIDEmpty
	}

	days := WeekDays(currentDate)
	result := make([]event.Event, 0)
	s.mu.RLock()
	defer s.mu.RUnlock()

	userDays, ok := s.data[userID]
	if !ok {
		return nil, event.ErrUserNotFound
	}

	for _, day := range days {
		events, ok := userDays[day.Format(dateFormat)]
		if !ok {
			continue
		}
		result = append(result, events...)
	}

	return result, nil
}

func (s *InMemoryStorage) GetEventsForMonth(userID string, currentDate time.Time) ([]event.Event, error) {
	if userID == "" {
		return nil, event.ErrUserIDEmpty
	}

	days := MonthDays(currentDate)
	result := make([]event.Event, 0)
	s.mu.RLock()
	defer s.mu.RUnlock()

	userDays, ok := s.data[userID]
	if !ok {
		return nil, event.ErrUserNotFound
	}

	for _, day := range days {
		events, ok := userDays[day.Format(dateFormat)]
		if !ok {
			continue
		}
		result = append(result, events...)
	}

	return result, nil
}
