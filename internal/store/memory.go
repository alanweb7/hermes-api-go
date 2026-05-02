package store

import (
	"errors"
	"sync"

	"github.com/alanweb7/hermes-api-go/internal/model"
)

var ErrNotFound = errors.New("not found")

type MemoryStore struct {
	mu        sync.RWMutex
	responses map[string]model.Response
	sessions  map[string]model.Session
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		responses: map[string]model.Response{},
		sessions:  map[string]model.Session{},
	}
}

func (s *MemoryStore) CreateResponse(r model.Response) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.responses[r.ID] = r
}

func (s *MemoryStore) GetResponse(id string) (model.Response, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.responses[id]
	if !ok {
		return model.Response{}, ErrNotFound
	}
	return r, nil
}

func (s *MemoryStore) UpdateResponse(id string, fn func(*model.Response)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.responses[id]
	if !ok {
		return ErrNotFound
	}
	fn(&r)
	s.responses[id] = r
	return nil
}

func (s *MemoryStore) CreateSession(sess model.Session) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[sess.ID] = sess
}

func (s *MemoryStore) HasSession(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.sessions[id]
	return ok
}
