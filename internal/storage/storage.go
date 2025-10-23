package storage

import (
	"sync"

	"eventCalendar/internal/event"
)

type InMemoryStorage struct {
	mu   sync.RWMutex
	data map[string]map[string][]event.Event
}

func NewInMemoryStorage() *InMemoryStorage {
	return &InMemoryStorage{
		data: make(map[string]map[string][]event.Event),
	}
}
