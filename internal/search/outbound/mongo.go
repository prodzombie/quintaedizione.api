package outbound

import (
	"context"
	"fmt"
	"sort"
	"strconv"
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
			var spellLevel *int32
			var spellRange, castingTime string
			var armorClass, hitPoints *int32
			var challengeRating *float64
			if collectionName == "spells" {
				spellLevel = int32Pointer(documentField(data, "level"))
				spellRange, _ = documentField(data, "range").(string)
				castingTime, _ = documentField(data, "casting_time").(string)
			}
			if collectionName == "monsters" {
				armor := documentField(data, "armor_class")
				if values, ok := armor.(bson.A); ok && len(values) > 0 {
					armor = documentField(values[0], "value")
				}
				armorClass = int32Pointer(armor)
				hitPoints = int32Pointer(documentField(data, "hit_points"))
				challengeRating = challengeRatingPointer(documentField(data, "challenge_rating"))
			}
			var description []string
			collectDescriptions(data, &description)
			entries = append(entries, search.Entry{
				Type: collectionName, ID: slug, ClassSlug: classSlug, Name: name,
				Description: strings.Join(description, "\n"), Language: language, Edition: edition,
				SpellLevel: spellLevel, SpellRange: spellRange, SpellCastingTime: castingTime,
				MonsterArmorClass: armorClass, MonsterHitPoints: hitPoints, MonsterChallengeRating: challengeRating,
			})
		}
	}
	return entries, nil
}

func int32Pointer(value any) *int32 {
	switch v := value.(type) {
	case int32:
		return &v
	case int64:
		n := int32(v)
		return &n
	case int:
		n := int32(v)
		return &n
	default:
		return nil
	}
}

func challengeRatingPointer(value any) *float64 {
	if value == nil {
		return nil
	}
	text := fmt.Sprint(value)
	if strings.Contains(text, "/") {
		parts := strings.SplitN(text, "/", 2)
		numerator, firstErr := strconv.ParseFloat(parts[0], 64)
		denominator, secondErr := strconv.ParseFloat(parts[1], 64)
		if firstErr == nil && secondErr == nil && denominator != 0 {
			rating := numerator / denominator
			return &rating
		}
	}
	rating, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil
	}
	return &rating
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
