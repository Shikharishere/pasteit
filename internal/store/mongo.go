package store

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

type MongoStore struct {
	collection *mongo.Collection
}

func NewMongoStore(ctx context.Context, uri, dbName string) (*MongoStore, *mongo.Client, error) {
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		return nil, nil, err
	}

	// Verify connection
	if err := client.Ping(ctx, nil); err != nil {
		return nil, nil, err
	}

	col := client.Database(dbName).Collection("pastes")

	// Auto-delete documents when ExpiresAt is reached
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "expiresAt", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0),
	}
	if _, err := col.Indexes().CreateOne(ctx, indexModel); err != nil {
		return nil, nil, err
	}

	return &MongoStore{collection: col}, client, nil
}

func (m *MongoStore) Add(ctx context.Context, req PasteRequest) (PasteResponse, error) {
	var hashedPassword string
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return PasteResponse{}, err
		}
		hashedPassword = string(hash)
	}

	paste := req.ToEntity(hashedPassword)

	res, err := m.collection.InsertOne(ctx, paste)
	if err != nil {
		return PasteResponse{}, err
	}

	paste.Id = res.InsertedID.(bson.ObjectID)
	return paste.ToResponse(), nil
}

func (m *MongoStore) Get(ctx context.Context, id string) (PasteResponse, error) {
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return PasteResponse{}, PasteNotFound
	}

	var paste Paste
	err = m.collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&paste)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return PasteResponse{}, PasteNotFound
	}
	if err != nil {
		return PasteResponse{}, err
	}

	// Exact expiration check (MongoDB's TTL sweeper runs roughly every 60s)
	if time.Now().After(paste.ExpiresAt) {
		_, _ = m.collection.DeleteOne(ctx, bson.M{"_id": objID})
		return PasteResponse{}, PasteExpired
	}

	// Return locked metadata without burning a view
	if paste.Password != "" {
		return paste.ToSecured(), nil
	}

	return m.consumeView(ctx, objID, paste)
}

func (m *MongoStore) Unlock(ctx context.Context, id, password string) (PasteResponse, error) {
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return PasteResponse{}, PasteNotFound
	}

	var paste Paste
	err = m.collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&paste)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return PasteResponse{}, PasteNotFound
	}
	if err != nil {
		return PasteResponse{}, err
	}

	if time.Now().After(paste.ExpiresAt) {
		_, _ = m.collection.DeleteOne(ctx, bson.M{"_id": objID})
		return PasteResponse{}, PasteExpired
	}

	if paste.Password != "" {
		if err := bcrypt.CompareHashAndPassword([]byte(paste.Password), []byte(password)); err != nil {
			return PasteResponse{}, Unauthorized
		}
	}

	return m.consumeView(ctx, objID, paste)
}

func (m *MongoStore) Delete(ctx context.Context, id string) (bool, error) {
	objID, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return false, PasteNotFound
	}

	res, err := m.collection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return false, err
	}
	if res.DeletedCount == 0 {
		return false, PasteNotFound
	}

	return true, nil
}

// consumeView atomically decrements remainingViews if maxViews is set,
func (m *MongoStore) consumeView(ctx context.Context, objID bson.ObjectID, paste Paste) (PasteResponse, error) {
	if paste.MaxViews == 0 {
		return paste.ToResponse(), nil
	}

	var updated Paste
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	filter := bson.M{"_id": objID, "remainingViews": bson.M{"$gt": 0}}
	update := bson.M{"$inc": bson.M{"remainingViews": -1}}

	err := m.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&updated)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return PasteResponse{}, PasteNotFound
	}
	if err != nil {
		return PasteResponse{}, err
	}

	// delete if view limit reached
	if updated.RemainingViews == 0 {
		_, _ = m.collection.DeleteOne(ctx, bson.M{"_id": objID})
	}

	return updated.ToResponse(), nil
}