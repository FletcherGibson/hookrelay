package events

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type Event struct {
	ID        string          `json:"id"`
	Topic     string          `json:"topic"`
	Payload   json.RawMessage `json:"payload"`
	CreatedAt time.Time       `json:"created_at"`
}

type Store interface {
	Create(context.Context, string, json.RawMessage) (Event, error)
	Get(context.Context, string) (Event, bool, error)
	List(context.Context) ([]Event, error)
}

type MemoryStore struct {
	mu     sync.RWMutex
	nextID int
	events []Event
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{nextID: 1}
}

func (s *MemoryStore) Create(_ context.Context, topic string, payload json.RawMessage) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	payloadCopy := append(json.RawMessage(nil), payload...)
	event := Event{
		ID:        fmt.Sprintf("evt_%06d", s.nextID),
		Topic:     topic,
		Payload:   payloadCopy,
		CreatedAt: time.Now().UTC(),
	}
	s.nextID++
	s.events = append(s.events, event)

	return event, nil
}

func (s *MemoryStore) Get(_ context.Context, id string) (Event, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, event := range s.events {
		if event.ID == id {
			return event, true, nil
		}
	}

	return Event{}, false, nil
}

func (s *MemoryStore) List(_ context.Context) ([]Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Event, len(s.events))
	copy(out, s.events)
	return out, nil
}
