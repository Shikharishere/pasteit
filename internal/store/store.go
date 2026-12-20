package store

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// sentinel errors (I don't even know why they are called sentinel)
var (
	InvalidPayload = errors.New("invalid request payload")
	PasteNotFound  = errors.New("paste not found")
	PasteExpired   = errors.New("paste expired")
	Unauthorized = errors.New("invalid password")
)

type PasteStore interface {
	Add(ctx context.Context, req PasteRequest) (PasteResponse, error)
	Get(ctx context.Context, id string) (PasteResponse, error)
	Unlock(ctx context.Context, id, password string) (PasteResponse, error)
	Delete(ctx context.Context, id string) (bool, error)
}

// request DTO
type PasteRequest struct {
	Content  string `json:"content" binding:"required,max=100000"`
	TTL      int    `json:"ttl" binding:"required"`
	MaxViews int    `json:"maxViews" binding:"omitempty,min=1"`
	Password string `json:"password" binding:"omitempty"`
}

// paste entity
type Paste struct {
	Id             bson.ObjectID `bson:"_id,omitempty"`
	Content        string        `bson:"content"`
	TTL            int           `bson:"ttl"`
	ExpiresAt      time.Time     `bson:"expiresAt"`
	MaxViews       int           `bson:"maxViews"`
	RemainingViews int           `bson:"remainingViews"`
	Password       string        `bson:"password,omitempty"`
}

// response DTO
type PasteResponse struct {
	Id             string       `json:"id"`
	Content        string    `json:"content,omitempty"`
	TTL            int       `json:"ttl,omitempty"`
	ExpiresAt      time.Time `json:"expiresAt,omitempty"`
	MaxViews       int       `json:"maxViews,omitempty"`
	RemainingViews int       `json:"remainingViews,omitempty"`
	Secured        bool      `json:"secured"`
}

// ToEntity converts an incoming PasteRequest DTO into a Paste entity.
func (r PasteRequest) ToEntity(hashedPassword string) *Paste {
	return &Paste{
		Id:             bson.NewObjectID(),
		Content:        r.Content,
		TTL:            r.TTL,
		ExpiresAt:      time.Now().Add(time.Duration(r.TTL) * time.Second),
		MaxViews:       r.MaxViews,
		RemainingViews: r.MaxViews,
		Password:       hashedPassword,
	}
}

// ToResponse converts a Paste entity into a safe PasteResponse DTO (omitting Password).
func (p *Paste) ToResponse() PasteResponse {
	return PasteResponse{
		Id:             p.Id.Hex(),
		Secured:        p.Password != "",
		Content:        p.Content,
		TTL:            p.TTL,
		ExpiresAt:      p.ExpiresAt,
		MaxViews:       p.MaxViews,
		RemainingViews: p.RemainingViews,
	}
}

// sets secured field to true 
func (p *Paste) ToSecured() PasteResponse {
	return PasteResponse{
		Id:             p.Id.Hex(),
		Secured:        true,
	}
}
