package outbound

import (
	"context"
	"errors"
	"fmt"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/monsters"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type MongoRepository struct {
	collection *mongo.Collection
	edition    string
}

var _ monsters.Repository = (*MongoRepository)(nil)

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{collection: db.Collection("monsters"), edition: edition}
}

func (r *MongoRepository) GetByID(ctx context.Context, slug string) (*monsters.Monster, error) {
	key := platformmongo.DocumentKey{Edition: r.edition, Language: cataloglanguage.FromContext(ctx), Slug: slug}
	var record platformmongo.Envelope[bson.M]
	err := r.collection.FindOne(ctx, key).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get monster %q from MongoDB: %w", slug, err)
	}

	return DecodeSource(record.Slug, record.Data)
}

func DecodeSource(slug string, source bson.M) (*monsters.Monster, error) {
	renameDescriptions(source)
	data, err := bson.Marshal(source)
	if err != nil {
		return nil, fmt.Errorf("encode monster %q from MongoDB: %w", slug, err)
	}
	var result monsters.Monster
	if err := bson.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("decode monster %q from MongoDB: %w", slug, err)
	}
	result.Slug = slug
	return &result, nil
}

func renameDescriptions(value any) {
	switch fields := value.(type) {
	case bson.M:
		if description, ok := fields["desc"]; ok {
			fields["description"] = description
			delete(fields, "desc")
		}
		for _, child := range fields {
			renameDescriptions(child)
		}
	case bson.D:
		for i := range fields {
			if fields[i].Key == "desc" {
				fields[i].Key = "description"
			}
			renameDescriptions(fields[i].Value)
		}
	case bson.A:
		for _, child := range fields {
			renameDescriptions(child)
		}
	}
}
