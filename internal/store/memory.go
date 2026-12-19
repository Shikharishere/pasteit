package store

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"
)

// request DTO
type PasteRequest struct {
	Content  string `json:"content" binding:"required,max=100000"`
	TTL      int    `json:"ttl" binding:"required"`
	MaxViews int    `json:"maxViews" binding:"omitempty,min=1,max=100"`
	Password string `json:"password" binding:"omitempty"`
}

// paste entity
type Paste struct {
	Id             int
	Content        string
	TTL            int
	ExpiresAt      time.Time
	MaxViews       int
	RemainingViews int
	Password       string
}

// resonse DTO
type PasteResponse struct {
	Id             int       `json:"id"`
	Content        string    `json:"content"`
	TTL            int       `json:"ttl"`
	ExpiresAt      time.Time `json:"expiresAt"`
	MaxViews       int       `json:"maxViews"`
	RemainingViews int       `json:"remainingViews"`
}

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

	if req.MaxViews == 0 {
		req.MaxViews = -67
	}

	paste := req.ToEntity(s.id)

	s.data[strconv.Itoa(s.id)] = paste

	s.id++

	return paste.ToResponse()
}

func (s *Store) Get(id string) (PasteResponse, error) {

	s.mu.Lock()         // acquire read lock
	defer s.mu.Unlock() // unlock

	paste := s.data[id]

	if paste == nil {
		return PasteResponse{}, errors.New("paste not found")
	}

	now := time.Now()
	if now.After(paste.ExpiresAt) {
		delete(s.data, id)
		return PasteResponse{}, errors.New("paste has expired")
	}

	if paste.MaxViews != -67 {
		if paste.RemainingViews == 0 {
			delete(s.data, id)
			return PasteResponse{}, errors.New("maximum view limit reached")
		}

		paste.RemainingViews--
	}

	return paste.ToResponse(), nil
}

func (s *Store) Delete(id string) (bool, error) {

	s.mu.Lock()         // aquire rw lock
	defer s.mu.Unlock() // unlock

	paste := s.data[id]

	if paste == nil {
		return false, errors.New("paste not found! Nothing to delete")
	}

	delete(s.data, id)

	return true, nil
}

// ToEntity converts an incoming PasteRequest DTO into a Paste entity.
func (r PasteRequest) ToEntity(id int) *Paste {
	return &Paste{
		Id:             id,
		Content:        r.Content,
		TTL:            r.TTL,
		ExpiresAt:      time.Now().Add(time.Duration(r.TTL) * time.Second),
		MaxViews:       r.MaxViews,
		RemainingViews: r.MaxViews,
		Password:       r.Password,
	}
}

// ToResponse converts a Paste entity into a safe PasteResponse DTO (omitting Password).
func (p *Paste) ToResponse() PasteResponse {
	return PasteResponse{
		Id:             p.Id,
		Content:        p.Content,
		TTL:            p.TTL,
		ExpiresAt:      p.ExpiresAt,
		MaxViews:       p.MaxViews,
		RemainingViews: p.RemainingViews,
	}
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