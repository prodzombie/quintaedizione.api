package main

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func migrateCollectionSlugs(ctx context.Context, collection *mongo.Collection) error {
	legacy := bson.M{"index": bson.M{"$exists": true}}
	missingSlug := bson.M{"$exists": false}
	pending := bson.M{"index": legacy["index"], "slug": missingSlug}
	cursor, err := collection.Find(ctx, pending)
	if err != nil {
		return fmt.Errorf("find legacy documents: %w", err)
	}
	defer cursor.Close(ctx)
	for cursor.Next(ctx) {
		var record struct {
			ID   string `bson:"_id"`
			Slug string `bson:"index"`
			Data bson.D `bson:"data"`
		}
		if err := cursor.Decode(&record); err != nil {
			return fmt.Errorf("decode legacy document: %w", err)
		}
		if record.Slug == "" {
			return fmt.Errorf("legacy document %q has an empty index", record.ID)
		}
		filter := bson.M{"_id": record.ID, "slug": missingSlug}
		update := bson.M{"$set": bson.M{"slug": record.Slug, "data": normalizeSourceData(record.Data, collection.Name())}}
		if _, err := collection.UpdateOne(ctx, filter, update); err != nil {
			return fmt.Errorf("migrate document %q: %w", record.ID, err)
		}
	}
	if err := cursor.Err(); err != nil {
		return fmt.Errorf("read legacy documents: %w", err)
	}

	// Keep the legacy key until the new unique index protects every document.
	indexes := collection.Indexes()
	_, err = indexes.CreateOne(ctx, mongo.IndexModel{
		Keys:    localizedSlugKey("slug"),
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return fmt.Errorf("create unique slug index: %w", err)
	}
	const indexNotFound = 27
	if err := indexes.DropWithKey(ctx, localizedSlugKey("index")); err != nil {
		var serverError mongo.ServerError
		if !errors.As(err, &serverError) || !serverError.HasErrorCode(indexNotFound) {
			return fmt.Errorf("drop legacy unique index: %w", err)
		}
	}
	if _, err := collection.UpdateMany(ctx, legacy, bson.M{"$unset": bson.M{"index": ""}}); err != nil {
		return fmt.Errorf("remove legacy document keys: %w", err)
	}
	return nil
}

func localizedSlugKey(field string) bson.D {
	return bson.D{{Key: "edition", Value: 1}, {Key: "language", Value: 1}, {Key: field, Value: 1}}
}
