package outbound

import (
	"context"
	"errors"
	"fmt"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/equipment"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type MongoRepository struct {
	collection *mongo.Collection
	edition    string
}

func (r *MongoRepository) GetCategory(ctx context.Context, slug string) (*equipment.Category, error) {
	key := platformmongo.DocumentKey{Edition: r.edition, Language: cataloglanguage.FromContext(ctx), Slug: slug}
	var record platformmongo.Envelope[equipment.Category]
	collection := r.collection.Database().Collection("equipment-categories")
	err := collection.FindOne(ctx, key).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, shared.NewNotFoundError("Equipment category", slug)
	}
	if err != nil {
		return nil, shared.NewInternalError(err)
	}
	return &record.Data, nil
}

var _ equipment.Repository = (*MongoRepository)(nil)

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{collection: db.Collection("equipment"), edition: edition}
}

func (r *MongoRepository) GetByID(ctx context.Context, slug string) (*equipment.Equipment, error) {
	key := platformmongo.DocumentKey{Edition: r.edition, Language: cataloglanguage.FromContext(ctx), Slug: slug}
	var record platformmongo.Envelope[bson.M]
	err := r.collection.FindOne(ctx, key).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get equipment %q from MongoDB: %w", slug, err)
	}

	result := equipment.Equipment(record.Data)
	if description, ok := result["desc"]; ok {
		result["description"] = description
		delete(result, "desc")
	}
	result["slug"] = record.Slug
	return &result, nil
}
