package outbound

import (
	"context"
	"errors"
	"fmt"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/spells"
)

type MongoRepository struct {
	collection *mongo.Collection
	edition    string
}

var _ spells.Repository = (*MongoRepository)(nil)

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{collection: db.Collection("spells"), edition: edition}
}

func (r *MongoRepository) GetByID(ctx context.Context, slug string) (*spells.Spell, error) {
	key := platformmongo.DocumentKey{Edition: r.edition, Language: cataloglanguage.FromContext(ctx), Slug: slug}
	var record platformmongo.Envelope[bson.M]
	err := r.collection.FindOne(ctx, key).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get spell %q from MongoDB: %w", slug, err)
	}

	renameDescription(record.Data)
	renameDescription(record.Data["dc"])
	saves, _ := record.Data["additional_saving_throws"].(bson.A)
	for _, save := range saves {
		renameDescription(save)
	}
	result := spells.Spell(record.Data)
	result["slug"] = record.Slug
	return &result, nil
}

func renameDescription(value any) {
	switch fields := value.(type) {
	case bson.M:
		if description, ok := fields["desc"]; ok {
			fields["description"] = description
			delete(fields, "desc")
		}
	case bson.D:
		for i := range fields {
			if fields[i].Key == "desc" {
				fields[i].Key = "description"
				return
			}
		}
	}
}
