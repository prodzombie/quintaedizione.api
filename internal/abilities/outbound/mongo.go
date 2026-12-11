package outbound

import (
	"context"
	"errors"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/abilities"
)

type MongoRepository struct {
	db      *mongo.Database
	edition string
}

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{db: db, edition: edition}
}

func (r *MongoRepository) FindAbilityScore(ctx context.Context, slug string) (*abilities.Detail, error) {
	return r.find(ctx, "ability-scores", slug)
}

func (r *MongoRepository) FindSkill(ctx context.Context, slug string) (*abilities.Detail, error) {
	return r.find(ctx, "skills", slug)
}

func (r *MongoRepository) find(ctx context.Context, collection, slug string) (*abilities.Detail, error) {
	filter := bson.M{"edition": r.edition, "language": cataloglanguage.FromContext(ctx), "slug": slug}
	var document struct {
		Data struct {
			Detail            abilities.Detail `bson:",inline"`
			LegacyDescription []string         `bson:"desc"`
			Description       string           `bson:"description"`
		} `bson:"data"`
	}
	if err := r.db.Collection(collection).FindOne(ctx, filter).Decode(&document); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	if r.edition == "5e" {
		document.Data.Detail.Description = document.Data.LegacyDescription
	} else {
		document.Data.Detail.Description = document.Data.Description
		if collection == "ability-scores" {
			document.Data.Detail.Description = []string{document.Data.Description}
		}
	}
	return &document.Data.Detail, nil
}
