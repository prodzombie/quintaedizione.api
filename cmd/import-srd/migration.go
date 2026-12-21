package main

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"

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
		update := bson.M{"$set": bson.M{"slug": record.Slug, "data": normalizeLegacyData(record.Data, collection.Name())}}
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

func normalizeLegacyData(value any, collection string) any {
	switch value := value.(type) {
	case bson.D:
		if collection == "monsters" {
			value = preserveSpellSlug(value)
		}
		value = slices.DeleteFunc(value, func(field bson.E) bool {
			return field.Key == "url" || field.Key == "class_levels" || field.Key == "from_pdf"
		})
		for i := range value {
			if value[i].Key == "index" {
				value[i].Key = "slug"
			}
			if collection == "backgrounds" && value[i].Key == "of" {
				ref, _ := value[i].Value.(bson.D)
				for _, field := range ref {
					if field.Key == "url" {
						source, _ := field.Value.(string)
						if kind := path.Base(path.Dir(source)); kind == "equipment" || kind == "equipment-categories" {
							value = append(value, bson.E{Key: "of_kind", Value: kind})
						}
					}
				}
			}
			value[i].Value = normalizeLegacyData(value[i].Value, collection)
		}
		return value
	case bson.A:
		for i := range value {
			value[i] = normalizeLegacyData(value[i], collection)
		}
		return value
	default:
		return value
	}
}

var spellReferenceURL = regexp.MustCompile(`^/api/[0-9]{4}/spells/([a-zA-Z0-9_-]+)$`)

func preserveSpellSlug(fields bson.D) bson.D {
	var source string
	for _, field := range fields {
		switch field.Key {
		case "index", "slug":
			return fields
		case "url":
			source, _ = field.Value.(string)
		}
	}
	if match := spellReferenceURL.FindStringSubmatch(source); match != nil {
		return append(fields, bson.E{Key: "slug", Value: match[1]})
	}
	return fields
}
