package outbound

import (
	"context"
	"errors"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/ancestry"
)

type MongoRepository struct {
	collection *mongo.Collection
	children   *mongo.Collection
	edition    string
}

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	parents, children := "races", "subraces"
	if edition == "5.5e" {
		parents, children = "species", "subspecies"
	}
	return &MongoRepository{
		collection: db.Collection(parents),
		children:   db.Collection(children),
		edition:    edition,
	}
}

func (r *MongoRepository) Find(ctx context.Context, slug string) (*ancestry.Parent, error) {
	filter := bson.M{"edition": r.edition, "language": cataloglanguage.FromContext(ctx), "slug": slug}
	var document struct {
		Data ancestry.Parent `bson:"data"`
	}
	if err := r.collection.FindOne(ctx, filter).Decode(&document); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &document.Data, nil
}

func (r *MongoRepository) FindChildren(ctx context.Context, slugs []string) (map[string]ancestry.Child, error) {
	filter := bson.M{"edition": r.edition, "language": cataloglanguage.FromContext(ctx), "slug": bson.M{"$in": slugs}}
	cursor, err := r.children.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	var documents []struct {
		Slug string `bson:"slug"`
		Data struct {
			ancestry.Child `bson:",inline"`
			Description    *string `bson:"desc"`
		} `bson:"data"`
	}
	if err := cursor.All(ctx, &documents); err != nil {
		return nil, err
	}
	children := make(map[string]ancestry.Child, len(documents))
	for _, document := range documents {
		child := document.Data.Child
		if document.Data.Description != nil {
			child.Description = []string{*document.Data.Description}
		}
		children[document.Slug] = child
	}
	return children, nil
}
