package persistence

import (
	"context"
	"devegopers-svc-notifications/internal/domain/contracts"
	"devegopers-svc-notifications/internal/domain/models"
	"devegopers-svc-notifications/internal/domain/types"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const (
	defaultCollection = "notifications"
	defaultTimeout    = 5 * time.Second
)

var (
	ErrNotFound = errors.New("notification not found")
)

type MongoRepository struct {
	client     *mongo.Client
	database   *mongo.Database
	collection *mongo.Collection
	timeout    time.Duration
}

var _ contracts.Persistence = (*MongoRepository)(nil)

type Config struct {
	URI        string
	Database   string
	Collection string
	Timeout    time.Duration
}

func NewMongoRepository(ctx context.Context, cfg Config) (*MongoRepository, error) {
	if cfg.URI == "" {
		return nil, fmt.Errorf("mongo uri is required")
	}
	if cfg.Database == "" {
		return nil, fmt.Errorf("mongo database is required")
	}

	colName := cfg.Collection
	if colName == "" {
		colName = defaultCollection
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = defaultTimeout
	}

	clientOpts := options.Client().
		ApplyURI(cfg.URI).
		SetConnectTimeout(timeout).
		SetServerSelectionTimeout(timeout)

	client, err := mongo.Connect(clientOpts)
	if err != nil {
		return nil, fmt.Errorf("connect mongo: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := client.Ping(pingCtx, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("ping mongo: %w", err)
	}

	db := client.Database(cfg.Database)
	col := db.Collection(colName)

	return &MongoRepository{
		client:     client,
		database:   db,
		collection: col,
		timeout:    timeout,
	}, nil
}

func (p *MongoRepository) Close(ctx context.Context) error {
	if p.client == nil {
		return nil
	}
	return p.client.Disconnect(ctx)
}

type notificationDocument struct {
	ID          string    `bson:"_id"`
	Slug        string    `bson:"slug"`
	Description string    `bson:"description"`
	Tags        string    `bson:"tags"`
	CreatedAt   time.Time `bson:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at"`
}

func toDocument(m models.notification) notificationDocument {
	return notificationDocument{
		ID:          m.Id,
		Slug:        m.Slug,
		Description: m.Description,
		Tags:        m.Tags,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}

func toModel(doc notificationDocument) models.notification {
	return models.notification{
		Id:          doc.ID,
		Slug:        doc.Slug,
		Description: doc.Description,
		Tags:        doc.Tags,
		CreatedAt:   doc.CreatedAt,
		UpdatedAt:   doc.UpdatedAt,
	}
}

func (p *MongoRepository) Create(model models.notification) error {
	ctx, cancel := context.WithTimeout(context.Background(), p.timeout)
	defer cancel()

	doc := toDocument(model)
	if _, err := p.collection.InsertOne(ctx, doc); err != nil {
		return fmt.Errorf("insert notification: %w", err)
	}
	return nil
}

func (p *MongoRepository) Update(model models.notification) error {
	ctx, cancel := context.WithTimeout(context.Background(), p.timeout)
	defer cancel()

	filter := bson.M{"_id": model.Id}
	update := bson.M{
		"$set": bson.M{
			"slug":        model.Slug,
			"description": model.Description,
			"tags":        model.Tags,
			"updated_at":  model.UpdatedAt,
		},
	}

	res, err := p.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("update notification: %w", err)
	}
	if res.MatchedCount == 0 {
		return fmt.Errorf("update notification %s: %w", model.Id, ErrNotFound)
	}
	return nil
}

func (p *MongoRepository) Delete(id types.Id) error {
	ctx, cancel := context.WithTimeout(context.Background(), p.timeout)
	defer cancel()

	filter := bson.M{"_id": id.Value()}
	res, err := p.collection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("delete notification: %w", err)
	}
	if res.DeletedCount == 0 {
		return fmt.Errorf("delete notification %s: %w", id.Value(), ErrNotFound)
	}
	return nil
}

func (p *MongoRepository) Get(id types.Id) (models.notification, error) {
	ctx, cancel := context.WithTimeout(context.Background(), p.timeout)
	defer cancel()

	filter := bson.M{"_id": id.Value()}
	var doc notificationDocument
	err := p.collection.FindOne(ctx, filter).Decode(&doc)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return models.notification{}, fmt.Errorf("get notification %s: %w", id.Value(), ErrNotFound)
		}
		return models.notification{}, fmt.Errorf("get notification: %w", err)
	}

	return toModel(doc), nil
}

func (p *MongoRepository) List() ([]models.notification, error) {
	ctx, cancel := context.WithTimeout(context.Background(), p.timeout)
	defer cancel()

	cursor, err := p.collection.Find(ctx, bson.D{})
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	var docs []notificationDocument
	if err := cursor.All(ctx, &docs); err != nil {
		return nil, fmt.Errorf("decode notifications: %w", err)
	}

	result := make([]models.notification, 0, len(docs))
	for _, doc := range docs {
		result = append(result, toModel(doc))
	}

	return result, nil
}
