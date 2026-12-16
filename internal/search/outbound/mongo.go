package outbound

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/search"
)

var catalogCollections = []string{
	"ability-scores", "alignments", "backgrounds", "classes", "conditions", "damage-types",
	"equipment", "equipment-categories", "feats", "languages", "magic-items", "monsters", "poisons", "proficiencies",
	"races", "rules", "skills", "spells", "subclasses", "species",
}

type MongoRepository struct {
	db *mongo.Database
}

func NewMongoRepository(db *mongo.Database) *MongoRepository {
	return &MongoRepository{db: db}
}

func (r *MongoRepository) Load(ctx context.Context, edition, language string) ([]search.Entry, error) {
	var entries []search.Entry
	for _, collectionName := range catalogCollections {
		collection := r.db.Collection(collectionName)
		cursor, err := collection.Find(ctx, bson.M{"edition": edition, "language": language})
		if err != nil {
			return nil, fmt.Errorf("find %s for search: %w", collectionName, err)
		}
		var records []bson.M
		if err := cursor.All(ctx, &records); err != nil {
			_ = cursor.Close(ctx)
			return nil, fmt.Errorf("read %s for search: %w", collectionName, err)
		}
		if err := cursor.Close(ctx); err != nil {
			return nil, fmt.Errorf("close %s search cursor: %w", collectionName, err)
		}
		for _, record := range records {
			data := record["data"]
			slug, _ := record["slug"].(string)
			if slug == "" {
				slug, _ = documentField(data, "slug").(string)
			}
			name, _ := documentField(data, "name").(string)
			if slug == "" || name == "" {
				continue
			}
			classSlug, _ := documentField(documentField(data, "class"), "slug").(string)
			spellLevel := ""
			if level := documentField(data, "level"); level != nil {
				spellLevel = fmt.Sprint(level)
			}
			spellRange, _ := documentField(data, "range").(string)
			castingTime, _ := documentField(data, "casting_time").(string)
			var description []string
			collectDescriptions(data, &description)
			entries = append(entries, search.Entry{
				Type: collectionName, ID: slug, ClassSlug: classSlug, Name: name,
				Description: strings.Join(description, "\n"), Language: language, Edition: edition,
				SpellLevel: spellLevel, SpellRange: spellRange, SpellCastingTime: castingTime,
			})
		}
	}
	return entries, nil
}

func documentField(value any, name string) any {
	switch document := value.(type) {
	case bson.M:
		return document[name]
	case bson.D:
		for _, field := range document {
			if field.Key == name {
				return field.Value
			}
		}
	}
	return nil
}

func collectDescriptions(value any, parts *[]string) {
	switch node := value.(type) {
	case bson.M:
		keys := make([]string, 0, len(node))
		for key := range node {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			child := node[key]
			if key == "desc" || key == "description" || key == "higher_level" {
				appendDescription(child, parts)
			}
			collectDescriptions(child, parts)
		}
	case bson.D:
		for _, field := range node {
			if field.Key == "desc" || field.Key == "description" || field.Key == "higher_level" {
				appendDescription(field.Value, parts)
			}
			collectDescriptions(field.Value, parts)
		}
	case bson.A:
		for _, child := range node {
			collectDescriptions(child, parts)
		}
	case []any:
		for _, child := range node {
			collectDescriptions(child, parts)
		}
	}
}

func appendDescription(value any, parts *[]string) {
	switch value := value.(type) {
	case string:
		*parts = append(*parts, value)
	case bson.A:
		for _, item := range value {
			if text, ok := item.(string); ok {
				*parts = append(*parts, text)
			}
		}
	case []any:
		for _, item := range value {
			if text, ok := item.(string); ok {
				*parts = append(*parts, text)
			}
		}
	case []string:
		*parts = append(*parts, value...)
	}
}
