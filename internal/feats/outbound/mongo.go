package outbound

import (
	"context"
	"errors"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/feats"
)

type MongoRepository struct {
	collection *mongo.Collection
	edition    string
}

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{collection: db.Collection("feats"), edition: edition}
}

func (r *MongoRepository) Find(ctx context.Context, slug string) (*feats.Feat, error) {
	filter := bson.M{"edition": r.edition, "language": cataloglanguage.FromContext(ctx), "slug": slug}
	var document struct {
		Data struct {
			Feat              feats.Feat    `bson:",inline"`
			LegacyDescription []string      `bson:"desc"`
			Description       string        `bson:"description"`
			Prerequisites     bson.RawValue `bson:"prerequisites"`
		} `bson:"data"`
	}
	if err := r.collection.FindOne(ctx, filter).Decode(&document); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	if r.edition == "5e" {
		document.Data.Feat.Description = document.Data.LegacyDescription
	} else {
		document.Data.Feat.Description = document.Data.Description
	}
	if raw := document.Data.Prerequisites; raw.Type != 0 && raw.Type != bson.TypeNull {
		if r.edition == "5e" {
			var prerequisites []feats.LegacyPrerequisite
			if err := raw.Unmarshal(&prerequisites); err != nil {
				return nil, err
			}
			document.Data.Feat.Prerequisites = prerequisites
		} else {
			var prerequisite feats.Prerequisite
			if err := raw.Unmarshal(&prerequisite); err != nil {
				return nil, err
			}
			document.Data.Feat.Prerequisites = prerequisite
		}
	}
	return &document.Data.Feat, nil
}
