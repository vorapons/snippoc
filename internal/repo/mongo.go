package repo

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"sniptest/internal/domain"
)

// MongoSnipRepository is a MongoDB implementation of SnipRepository
type MongoSnipRepository struct {
	collection *mongo.Collection
	ttlDays    int
}

// mongoSnip is the MongoDB document structure
type mongoSnip struct {
	Code        string     `bson:"code"`
	Text        string     `bson:"text"`
	CreatedAt   time.Time  `bson:"createdAt"`
	ExpiresAt   *time.Time `bson:"expiresAt,omitempty"`
	ContentType string     `bson:"contentType"`
}

// NewMongoSnipRepository creates a new MongoDB repository
func NewMongoSnipRepository(db *mongo.Database, collectionName string, ttlDays int) *MongoSnipRepository {
	collection := db.Collection(collectionName)
	
	// Create TTL index on expiresAt field
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	indexModel := mongo.IndexModel{
		Keys: bson.D{{Key: "expiresAt", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(0), // TTL index, documents expire at expiresAt time
	}
	
	_, err := collection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		// Log error but don't fail - index might already exist
		// In production, you'd want proper logging here
	}
	
	// Create unique index on code field
	uniqueIndexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "code", Value: 1}},
		Options: options.Index().SetUnique(true),
	}
	
	_, err = collection.Indexes().CreateOne(ctx, uniqueIndexModel)
	if err != nil {
		// Log error but don't fail
	}
	
	return &MongoSnipRepository{
		collection: collection,
		ttlDays:    ttlDays,
	}
}

// Save stores a snippet in MongoDB
func (r *MongoSnipRepository) Save(ctx context.Context, snip *domain.Snip) error {
	// Convert domain model to MongoDB document
	doc := mongoSnip{
		Code:        snip.Code,
		Text:        snip.Text,
		CreatedAt:   snip.CreatedAt,
		ExpiresAt:   snip.ExpiresAt,
		ContentType: snip.ContentType,
	}
	
	// If no explicit expiration is set and we have a default TTL, set it
	if doc.ExpiresAt == nil && r.ttlDays > 0 {
		exp := time.Now().Add(time.Duration(r.ttlDays) * 24 * time.Hour)
		doc.ExpiresAt = &exp
	}
	
	_, err := r.collection.InsertOne(ctx, doc)
	if err != nil {
		// Check if it's a duplicate key error (collision)
		if mongo.IsDuplicateKeyError(err) {
			return domain.ErrCodeCollision
		}
		return err
	}
	
	return nil
}

// GetByCode retrieves a snippet by its code
func (r *MongoSnipRepository) GetByCode(ctx context.Context, code string) (*domain.Snip, error) {
	var doc mongoSnip
	
	err := r.collection.FindOne(ctx, bson.M{"code": code}).Decode(&doc)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, domain.ErrSnipNotFound
		}
		return nil, err
	}
	
	// Convert MongoDB document to domain model
	snip := &domain.Snip{
		Code:        doc.Code,
		Text:        doc.Text,
		CreatedAt:   doc.CreatedAt,
		ExpiresAt:   doc.ExpiresAt,
		ContentType: doc.ContentType,
	}
	
	return snip, nil
}
