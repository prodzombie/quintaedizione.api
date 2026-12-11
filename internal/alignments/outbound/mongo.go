package outbound

import (
	"context"
	"errors"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/alignments"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type MongoRepository struct {
	collection *mongo.Collection
	edition    string
}

var _ alignments.Repository = (*MongoRepository)(nil)

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{collection: db.Collection("alignments"), edition: edition}
}

type document struct {
	Name         string  `bson:"name"`
	Abbreviation string  `bson:"abbreviation"`
	LegacyDesc   string  `bson:"desc"`
	Description  *string `bson:"description"`
}

func (r *MongoRepository) GetBySlug(ctx context.Context, slug string) (*alignments.Alignment, error) {
	key := platformmongo.DocumentKey{Edition: r.edition, Language: cataloglanguage.FromContext(ctx), Slug: slug}
	var record platformmongo.Envelope[document]
	err := r.collection.FindOne(ctx, key).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	description := record.Data.LegacyDesc
	if record.Data.Description != nil {
		description = *record.Data.Description
	}
	return &alignments.Alignment{
		Slug:         record.Slug,
		Name:         record.Data.Name,
		Abbreviation: record.Data.Abbreviation,
		Description:  []string{description},
	}, nil
}
