package datedrop

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrNotFound = errors.New("datedrop not found")
)

// Store defines the interface for DateDrop data access.
type Store interface {
	Create(dd *DateDrop) error
	Get(id string) (*DateDrop, error)
	List() ([]*DateDrop, error)
	Update(dd *DateDrop) error
	Delete(id string) error
	Reset() error
}

// InMemoryStore is a thread-safe in-memory implementation of the Store interface.
type InMemoryStore struct {
	mu   sync.RWMutex
	data map[string]*DateDrop
}

// NewInMemoryStore creates a new InMemoryStore.
func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		data: make(map[string]*DateDrop),
	}
}

func (s *InMemoryStore) Reset() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data = make(map[string]*DateDrop)
	return nil
}

func (s *InMemoryStore) Create(dd *DateDrop) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	dd.CreatedAt = time.Now()
	dd.UpdatedAt = time.Now()
	s.data[dd.ID] = dd
	return nil
}

func (s *InMemoryStore) Get(id string) (*DateDrop, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	dd, ok := s.data[id]
	if !ok {
		return nil, ErrNotFound
	}
	return dd, nil
}

func (s *InMemoryStore) List() ([]*DateDrop, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var all []*DateDrop
	for _, dd := range s.data {
		all = append(all, dd)
	}
	return all, nil
}

func (s *InMemoryStore) Update(dd *DateDrop) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data[dd.ID]; !ok {
		return ErrNotFound
	}

	dd.UpdatedAt = time.Now()
	s.data[dd.ID] = dd
	return nil
}

func (s *InMemoryStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data[id]; !ok {
		return ErrNotFound
	}

	delete(s.data, id)
	return nil
}