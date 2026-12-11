package outbound

import (
	"context"
	"errors"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/damagetypes"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type MongoRepository struct {
	collection *mongo.Collection
	edition    string
}

var _ damagetypes.Repository = (*MongoRepository)(nil)

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{collection: db.Collection("damage-types"), edition: edition}
}

type document struct {
	Name       string   `bson:"name"`
	Paragraphs []string `bson:"desc"`
	Text       *string  `bson:"description"`
}

func (r *MongoRepository) GetBySlug(ctx context.Context, slug string) (*damagetypes.DamageType, error) {
	key := platformmongo.DocumentKey{Edition: r.edition, Language: cataloglanguage.FromContext(ctx), Slug: slug}
	var record platformmongo.Envelope[document]
	err := r.collection.FindOne(ctx, key).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	description := record.Data.Paragraphs
	if record.Data.Text != nil {
		description = []string{*record.Data.Text}
	}
	return &damagetypes.DamageType{
		Slug:        record.Slug,
		Name:        record.Data.Name,
		Description: description,
	}, nil
}
