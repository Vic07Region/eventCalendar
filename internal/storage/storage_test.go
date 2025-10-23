package storage

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"eventCalendar/internal/event"
)

func TestInMemoryStorage_CreateEvent(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	date := time.Date(2025, 10, 23, 0, 0, 0, 0, time.UTC)
	text := "Test event"

	id, err := s.CreateEvent(userID, date, text)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, id)

	events, err := s.GetEventsForDay(userID, date)
	require.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, text, events[0].Text)
	assert.Equal(t, id, events[0].ID)
}

func TestInMemoryStorage_CreateEvent_EmptyUserID(t *testing.T) {
	s := NewInMemoryStorage()
	id, err := s.CreateEvent("", time.Now(), "text")
	assert.ErrorIs(t, err, event.ErrUserIDEmpty)
	assert.Equal(t, uuid.Nil, id)
}

func TestInMemoryStorage_UpdateEvent(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	date := time.Date(2025, 10, 23, 0, 0, 0, 0, time.UTC)
	id, err := s.CreateEvent(userID, date, "old text")
	require.NoError(t, err)

	err = s.UpdateEvent(userID, date, id, "new text")
	require.NoError(t, err)

	events, err := s.GetEventsForDay(userID, date)
	require.NoError(t, err)
	assert.Equal(t, "new text", events[0].Text)
}

func TestInMemoryStorage_UpdateEvent_UserNotFound(t *testing.T) {
	s := NewInMemoryStorage()
	err := s.UpdateEvent("nonexistent", time.Now(), uuid.New(), "text")
	assert.ErrorIs(t, err, event.ErrUserNotFound)
}

func TestInMemoryStorage_UpdateEvent_EventNotFound(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	date := time.Now()
	_, err := s.CreateEvent(userID, date, "text")
	require.NoError(t, err)

	err = s.UpdateEvent(userID, date, uuid.New(), "new text")
	assert.ErrorIs(t, err, event.ErrEventNotFound)
}

func TestInMemoryStorage_UpdateEvent_EmptyUserID(t *testing.T) {
	s := NewInMemoryStorage()
	err := s.UpdateEvent("", time.Now(), uuid.New(), "text")
	assert.ErrorIs(t, err, event.ErrUserIDEmpty)
}

func TestInMemoryStorage_DeleteEvent(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	date := time.Date(2025, 10, 23, 0, 0, 0, 0, time.UTC)
	id1, _ := s.CreateEvent(userID, date, "event1")
	id2, _ := s.CreateEvent(userID, date, "event2")

	err := s.DeleteEvent(userID, date, id1)
	require.NoError(t, err)

	events, err := s.GetEventsForDay(userID, date)
	require.NoError(t, err)
	assert.Len(t, events, 1)
	assert.Equal(t, id2, events[0].ID)
}

func TestInMemoryStorage_DeleteEvent_LastEvent(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	date := time.Now()
	id, _ := s.CreateEvent(userID, date, "only event")

	err := s.DeleteEvent(userID, date, id)
	require.NoError(t, err)

	_, err = s.GetEventsForDay(userID, date)
	assert.ErrorIs(t, err, event.ErrEventNotFound)
}

func TestInMemoryStorage_DeleteEvent_UserNotFound(t *testing.T) {
	s := NewInMemoryStorage()
	err := s.DeleteEvent("nonexistent", time.Now(), uuid.New())
	assert.ErrorIs(t, err, event.ErrUserNotFound)
}

func TestInMemoryStorage_DeleteEvent_EventNotFound(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	date := time.Now()
	_, err := s.CreateEvent(userID, date, "text")
	require.NoError(t, err)

	err = s.DeleteEvent(userID, date, uuid.New())
	assert.ErrorIs(t, err, event.ErrEventNotFound)
}

func TestInMemoryStorage_DeleteEvent_EmptyUserID(t *testing.T) {
	s := NewInMemoryStorage()
	err := s.DeleteEvent("", time.Now(), uuid.New())
	assert.ErrorIs(t, err, event.ErrUserIDEmpty)
}

func TestInMemoryStorage_GetEventsForDay(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	date := time.Date(2025, 10, 23, 0, 0, 0, 0, time.UTC)
	_, err := s.CreateEvent(userID, date, "event")
	require.NoError(t, err)

	events, err := s.GetEventsForDay(userID, date)
	require.NoError(t, err)
	assert.Len(t, events, 1)
}

func TestInMemoryStorage_GetEventsForDay_UserNotFound(t *testing.T) {
	s := NewInMemoryStorage()
	_, err := s.GetEventsForDay("nonexistent", time.Now())
	assert.ErrorIs(t, err, event.ErrUserNotFound)
}

func TestInMemoryStorage_GetEventsForDay_NoEvents(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	_, err := s.CreateEvent(userID, time.Now(), "event")
	require.NoError(t, err)

	emptyDate := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	_, err = s.GetEventsForDay(userID, emptyDate)
	assert.ErrorIs(t, err, event.ErrEventNotFound)
}

func TestInMemoryStorage_GetEventsForDay_EmptyUserID(t *testing.T) {
	s := NewInMemoryStorage()
	_, err := s.GetEventsForDay("", time.Now())
	assert.ErrorIs(t, err, event.ErrUserIDEmpty)
}

func TestInMemoryStorage_GetEventsForWeek(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	monday := time.Date(2025, 10, 20, 0, 0, 0, 0, time.UTC)

	for i := 0; i < 7; i++ {
		date := monday.AddDate(0, 0, i)
		_, err := s.CreateEvent(userID, date, "daily event")
		require.NoError(t, err)
	}

	events, err := s.GetEventsForWeek(userID, monday.AddDate(0, 0, 3))
	require.NoError(t, err)
	assert.Len(t, events, 7)
}

func TestInMemoryStorage_GetEventsForWeek_NoEvents(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	_, err := s.CreateEvent(userID, time.Now(), "event")
	require.NoError(t, err)

	farDate := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	events, err := s.GetEventsForWeek(userID, farDate)
	require.NoError(t, err)
	assert.Empty(t, events)
}

func TestInMemoryStorage_GetEventsForWeek_UserNotFound(t *testing.T) {
	s := NewInMemoryStorage()
	_, err := s.GetEventsForWeek("nonexistent", time.Now())
	assert.ErrorIs(t, err, event.ErrUserNotFound)
}

func TestInMemoryStorage_GetEventsForWeek_EmptyUserID(t *testing.T) {
	s := NewInMemoryStorage()
	_, err := s.GetEventsForWeek("", time.Now())
	assert.ErrorIs(t, err, event.ErrUserIDEmpty)
}

func TestInMemoryStorage_GetEventsForMonth(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	firstDay := time.Date(2025, 10, 1, 0, 0, 0, 0, time.UTC)
	daysInOct2025 := 31

	for i := 0; i < daysInOct2025; i++ {
		date := firstDay.AddDate(0, 0, i)
		_, err := s.CreateEvent(userID, date, "monthly event")
		require.NoError(t, err)
	}

	events, err := s.GetEventsForMonth(userID, firstDay)
	require.NoError(t, err)
	assert.Len(t, events, daysInOct2025)
}

func TestInMemoryStorage_GetEventsForMonth_NoEvents(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	_, err := s.CreateEvent(userID, time.Now(), "event")
	require.NoError(t, err)

	farDate := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	events, err := s.GetEventsForMonth(userID, farDate)
	require.NoError(t, err)
	assert.Empty(t, events)
}

func TestInMemoryStorage_GetEventsForMonth_UserNotFound(t *testing.T) {
	s := NewInMemoryStorage()
	_, err := s.GetEventsForMonth("nonexistent", time.Now())
	assert.ErrorIs(t, err, event.ErrUserNotFound)
}

func TestInMemoryStorage_GetEventsForMonth_EmptyUserID(t *testing.T) {
	s := NewInMemoryStorage()
	_, err := s.GetEventsForMonth("", time.Now())
	assert.ErrorIs(t, err, event.ErrUserIDEmpty)
}

func TestInMemoryStorage_IsolationBetweenUsers(t *testing.T) {
	s := NewInMemoryStorage()
	user1, user2 := "user1", "user2"
	date := time.Now()

	id1, err := s.CreateEvent(user1, date, "user1 event")
	require.NoError(t, err)
	id2, err := s.CreateEvent(user2, date, "user2 event")
	require.NoError(t, err)

	events1, _ := s.GetEventsForDay(user1, date)
	events2, _ := s.GetEventsForDay(user2, date)

	assert.Len(t, events1, 1)
	assert.Len(t, events2, 1)
	assert.Equal(t, id1, events1[0].ID)
	assert.Equal(t, id2, events2[0].ID)
	assert.Equal(t, "user1 event", events1[0].Text)
	assert.Equal(t, "user2 event", events2[0].Text)
}

// === Конкурентные тесты ===

func TestInMemoryStorage_ConcurrentCreate(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	date := time.Now()
	const N = 100

	var wg sync.WaitGroup
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.CreateEvent(userID, date, "concurrent event")
			assert.NoError(t, err)
		}()
	}
	wg.Wait()

	events, err := s.GetEventsForDay(userID, date)
	require.NoError(t, err)
	assert.Len(t, events, N)
}

func TestInMemoryStorage_ConcurrentReadWrite(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	date := time.Now()

	id, err := s.CreateEvent(userID, date, "initial")
	require.NoError(t, err)

	const N = 50
	var wg sync.WaitGroup

	// Обновления
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			err := s.UpdateEvent(userID, date, id, "updated "+string(rune('0'+i%10)))
			assert.NoError(t, err)
		}(i)
	}

	// Чтения
	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.GetEventsForDay(userID, date)
			assert.NoError(t, err)
		}()
	}

	wg.Wait()
}

func TestInMemoryStorage_ConcurrentCreateDelete(t *testing.T) {
	s := NewInMemoryStorage()
	userID := "user1"
	date := time.Now()
	const N = 100

	// 1. Создаём события конкурентно и собираем их ID
	var wg sync.WaitGroup
	var mu sync.Mutex
	var ids []uuid.UUID

	for i := 0; i < N; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := s.CreateEvent(userID, date, "to delete")
			assert.NoError(t, err)

			mu.Lock()
			ids = append(ids, id)
			mu.Unlock()
		}()
	}
	wg.Wait()

	// 2. Удаляем конкурентно
	wg = sync.WaitGroup{}
	for _, id := range ids {
		wg.Add(1)
		go func(id uuid.UUID) {
			defer wg.Done()
			err := s.DeleteEvent(userID, date, id)
			assert.NoError(t, err)
		}(id)
	}
	wg.Wait()

	// 3. Проверяем, что все удалены
	_, err := s.GetEventsForDay(userID, date)
	assert.ErrorIs(t, err, event.ErrEventNotFound)
}
