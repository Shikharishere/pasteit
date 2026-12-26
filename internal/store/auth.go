package store

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	EmailTaken         = errors.New("email already registered")
	InvalidCredentials = errors.New("invalid email or password")
	InvalidToken       = errors.New("invalid or expired token")
)

type User struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Email        string        `bson:"email" json:"email"`
	PasswordHash string        `bson:"passwordHash,omitempty" json:"-"`
	GoogleID     string        `bson:"googleId,omitempty" json:"-"`
	CreatedAt    time.Time     `bson:"createdAt" json:"createdAt"`
}

type RefreshToken struct {
	ID        bson.ObjectID `bson:"_id,omitempty"`
	UserID    bson.ObjectID `bson:"userId"`
	TokenHash string        `bson:"tokenHash"`
	ExpiresAt time.Time     `bson:"expiresAt"`
}

type AuthStore struct {
	users  *mongo.Collection
	tokens *mongo.Collection
}

func NewAuthStore(ctx context.Context, client *mongo.Client, dbName string) (*AuthStore, error) {
	db := client.Database(dbName)
	users := db.Collection("users")
	tokens := db.Collection("refresh_tokens")

	// Unique email index
	_, err := users.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return nil, err
	}

	// Auto-expire refresh tokens in MongoDB
	_, err = tokens.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "expiresAt", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0),
	})
	if err != nil {
		return nil, err
	}

	return &AuthStore{users: users, tokens: tokens}, nil
}

func (s *AuthStore) CreateUser(ctx context.Context, email, passwordHash string) (User, error) {
	user := User{
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now(),
	}
	res, err := s.users.InsertOne(ctx, user)
	if mongo.IsDuplicateKeyError(err) {
		return User{}, EmailTaken
	}
	if err != nil {
		return User{}, err
	}
	user.ID = res.InsertedID.(bson.ObjectID)
	return user, nil
}

func (s *AuthStore) FindUserByEmail(ctx context.Context, email string) (User, error) {
	var user User
	err := s.users.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return User{}, InvalidCredentials
	}
	return user, err
}

func (s *AuthStore) FindUserByID(ctx context.Context, id string) (User, error) {
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return User{}, InvalidToken
	}
	var user User
	err = s.users.FindOne(ctx, bson.M{"_id": objID}).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return User{}, InvalidToken
	}
	return user, err
}

func (s *AuthStore) SaveRefreshToken(ctx context.Context, userID bson.ObjectID, tokenHash string, expiresAt time.Time) error {
	_, err := s.tokens.InsertOne(ctx, RefreshToken{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	return err
}

// ConsumeRefreshToken finds and deletes a refresh token (enforces one-time rotation).
func (s *AuthStore) ConsumeRefreshToken(ctx context.Context, tokenHash string) (bson.ObjectID, error) {
	var rt RefreshToken
	err := s.tokens.FindOneAndDelete(ctx, bson.M{
		"tokenHash": tokenHash,
		"expiresAt": bson.M{"$gt": time.Now()},
	}).Decode(&rt)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return bson.NilObjectID, InvalidToken
	}
	return rt.UserID, err
}

func (s *AuthStore) DeleteRefreshToken(ctx context.Context, tokenHash string) error {
	_, err := s.tokens.DeleteOne(ctx, bson.M{"tokenHash": tokenHash})
	return err
}