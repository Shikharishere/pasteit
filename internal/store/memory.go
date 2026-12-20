package store

import (
	"context"
	"strconv"
	"sync"
	"time"

)


type Store struct {
	mu   sync.RWMutex
	data map[string]*Paste
	id   int
}

func New() *Store {
	return &Store{
		data: make(map[string]*Paste),
	}
}

func (s *Store) Add(req PasteRequest) PasteResponse {

	s.mu.Lock()         // acquire lock
	defer s.mu.Unlock() // unlock

	paste := req.ToEntity("")

	s.data[strconv.Itoa(s.id)] = paste

	s.id++

	return paste.ToResponse()
}

func (s *Store) Get(id string) (PasteResponse, error) {

	s.mu.Lock()         // acquire read lock
	defer s.mu.Unlock() // unlock

	paste := s.data[id]

	if paste == nil {
		return PasteResponse{}, PasteNotFound
	}

	now := time.Now()
	if now.After(paste.ExpiresAt) {
		delete(s.data, id)
		return PasteResponse{}, PasteExpired
	}

	if paste.Password != "" {
		return paste.ToSecured(), nil
	}

	if paste.MaxViews > 0 {
		paste.RemainingViews--
		if paste.RemainingViews == 0 {
			delete(s.data, id)
		}
	}

	return paste.ToResponse(), nil
}

func (s *Store) Delete(id string) (bool, error) {

	s.mu.Lock()         // aquire rw lock
	defer s.mu.Unlock() // unlock

	paste := s.data[id]

	if paste == nil {
		return false, PasteNotFound
	}

	delete(s.data, id)

	return true, nil
}

func (s *Store) StartCleanup(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// fires every interval
			s.deleteExpired()

		case <-ctx.Done():
			// Ctrl + C or context cancelled
			return
		}
	}
}

func (s *Store) deleteExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for id, paste := range s.data {
		if now.After(paste.ExpiresAt) {
			delete(s.data, id)
		}
	}
}
