package outbound

import (
	"context"
	"errors"
	"fmt"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/mongo"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/poisons"
)

type MongoRepository struct {
	collection *mongo.Collection
	edition    string
}

var _ poisons.Repository = (*MongoRepository)(nil)

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{collection: db.Collection("poisons"), edition: edition}
}

func (r *MongoRepository) GetByID(ctx context.Context, slug string) (*poisons.Poison, error) {
	key := platformmongo.DocumentKey{Edition: r.edition, Language: cataloglanguage.FromContext(ctx), Slug: slug}
	var record platformmongo.Envelope[mongoPoison]
	err := r.collection.FindOne(ctx, key).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get poison %q from MongoDB: %w", slug, err)
	}

	result := poisons.Poison{
		Slug:        record.Slug,
		Name:        record.Data.Name,
		Cost:        record.Data.Cost,
		CostUnit:    record.Data.CostUnit,
		Type:        record.Data.Type,
		Description: []string{record.Data.Description},
	}
	return &result, nil
}

type mongoPoison struct {
	Name        string  `bson:"name"`
	Cost        int     `bson:"cost"`
	CostUnit    *string `bson:"cost_unit"`
	Type        string  `bson:"type"`
	Description string  `bson:"description"`
}
