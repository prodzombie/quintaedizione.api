package outbound

import (
	"context"
	"errors"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/mongo"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/rules"
)

type MongoRepository struct {
	collection *mongo.Collection
	edition    string
}

var _ rules.Repository = (*MongoRepository)(nil)

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{collection: db.Collection("rules"), edition: edition}
}

type document struct {
	Name        string            `bson:"name"`
	Description *string           `bson:"desc"`
	Parent      *rules.Reference  `bson:"parent"`
	Children    []rules.Reference `bson:"children"`
}

func (r *MongoRepository) GetBySlug(ctx context.Context, slug string) (*rules.Rule, error) {
	key := platformmongo.DocumentKey{Edition: r.edition, Language: cataloglanguage.FromContext(ctx), Slug: slug}
	var record platformmongo.Envelope[document]
	err := r.collection.FindOne(ctx, key).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &rules.Rule{
		Slug: record.Slug, Name: record.Data.Name, Description: record.Data.Description,
		Parent: record.Data.Parent, Children: record.Data.Children,
	}, nil
}
