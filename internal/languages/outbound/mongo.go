package outbound

import (
	"context"
	"errors"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/languages"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type MongoRepository struct {
	collection *mongo.Collection
	edition    string
}

var _ languages.Repository = (*MongoRepository)(nil)

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{collection: db.Collection("languages"), edition: edition}
}

type document struct {
	Name            string    `bson:"name"`
	Description     *string   `bson:"desc"`
	Type            *string   `bson:"type"`
	TypicalSpeakers *[]string `bson:"typical_speakers"`
	Script          *string   `bson:"script"`
	IsRare          *bool     `bson:"is_rare"`
	Note            *string   `bson:"note"`
}

func (r *MongoRepository) GetBySlug(ctx context.Context, slug string) (*languages.Language, error) {
	key := platformmongo.DocumentKey{Edition: r.edition, Language: cataloglanguage.FromContext(ctx), Slug: slug}
	var record platformmongo.Envelope[document]
	err := r.collection.FindOne(ctx, key).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var description []string
	if record.Data.Description != nil {
		description = []string{*record.Data.Description}
	}
	return &languages.Language{
		Slug:            record.Slug,
		Name:            record.Data.Name,
		Description:     description,
		Type:            record.Data.Type,
		TypicalSpeakers: record.Data.TypicalSpeakers,
		Script:          record.Data.Script,
		IsRare:          record.Data.IsRare,
		Note:            record.Data.Note,
	}, nil
}
