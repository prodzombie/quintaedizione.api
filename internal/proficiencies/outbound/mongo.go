package outbound

import (
	"context"
	"errors"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/proficiencies"
)

type MongoRepository struct {
	collection *mongo.Collection
	edition    string
}

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{collection: db.Collection("proficiencies"), edition: edition}
}

func (r *MongoRepository) Find(ctx context.Context, slug string) (*proficiencies.Proficiency, error) {
	filter := bson.M{"edition": r.edition, "language": cataloglanguage.FromContext(ctx), "slug": slug}
	var document struct {
		Data proficiencies.Proficiency `bson:"data"`
	}
	if err := r.collection.FindOne(ctx, filter).Decode(&document); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &document.Data, nil
}
