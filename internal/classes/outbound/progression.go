package outbound

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/prodzombie/quintaedizione.api/internal/classes"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type mongoReference struct {
	Slug string `bson:"slug"`
}

type mongoLevelData struct {
	Number        int                `bson:"level"`
	Subclass      mongoReference     `bson:"subclass"`
	Features      []mongoReference   `bson:"features"`
	ClassSpecific mongoClassSpecific `bson:"class_specific"`
}

type mongoClassSpecific struct {
	RageCount       *int `bson:"rage_count"`
	RageDamageBonus *int `bson:"rage_damage_bonus"`
}

type mongoFeatureData struct {
	Name          string   `bson:"name"`
	Description   string   `bson:"description"`
	Description5e []string `bson:"desc"`
}

func (r *MongoRepository) LoadClassProgression(ctx context.Context, classID, language string) (classes.ClassProgressionSource, error) {
	filter := bson.D{
		{Key: "edition", Value: r.edition},
		{Key: "language", Value: language},
		{Key: "data.class.slug", Value: classID},
	}
	result, err := r.loadLevels(ctx, filter, filter)
	if err != nil {
		return classes.ClassProgressionSource{}, err
	}
	subclasses, err := findProgressionRecords[mongoSubclassData](ctx, r.subclasses, filter,
		options.Find().SetSort(bson.D{{Key: "data.name", Value: 1}, {Key: "slug", Value: 1}}))
	if err != nil {
		return classes.ClassProgressionSource{}, err
	}

	result.Subclasses = make([]classes.Subclass, 0, len(subclasses))
	for _, subclass := range subclasses {
		result.Subclasses = append(result.Subclasses, decodeSubclass(subclass))
	}
	return result, nil
}

func (r *MongoRepository) loadLevels(ctx context.Context, levelFilter, featureFilter bson.D) (classes.ClassProgressionSource, error) {
	levels, err := findProgressionRecords[mongoLevelData](ctx, r.levels, levelFilter,
		options.Find().SetSort(bson.D{{Key: "data.level", Value: 1}, {Key: "slug", Value: 1}}))
	if err != nil {
		return classes.ClassProgressionSource{}, err
	}
	result := classes.ClassProgressionSource{Levels: make([]classes.LevelReferences, 0, len(levels))}
	featureIDs := make(map[string]struct{})
	for _, record := range levels {
		level := classes.LevelReferences{
			Number: record.Data.Number, SubclassID: record.Data.Subclass.Slug,
			RageCount: record.Data.ClassSpecific.RageCount, RageDamageBonus: record.Data.ClassSpecific.RageDamageBonus,
		}
		for _, feature := range record.Data.Features {
			level.FeatureIDs = append(level.FeatureIDs, feature.Slug)
			featureIDs[feature.Slug] = struct{}{}
		}
		result.Levels = append(result.Levels, level)
	}
	if len(featureIDs) == 0 {
		return result, nil
	}
	featureFilter = append(featureFilter, bson.E{Key: "slug", Value: bson.M{"$in": slices.Collect(maps.Keys(featureIDs))}})
	features, err := findProgressionRecords[mongoFeatureData](ctx, r.features, featureFilter)
	if err != nil {
		return classes.ClassProgressionSource{}, err
	}
	result.Features = make(map[string]classes.Feature, len(features))
	for _, feature := range features {
		description := feature.Data.Description
		if r.edition == "5e" {
			description = strings.Join(feature.Data.Description5e, "\n\n")
		}
		result.Features[feature.Slug] = classes.Feature{
			ID: feature.Slug, Name: feature.Data.Name, Description: description,
		}
	}
	return result, nil
}

func findProgressionRecords[T any](ctx context.Context, collection *mongo.Collection, filter bson.D,
	opts ...options.Lister[options.FindOptions]) ([]platformmongo.Envelope[T], error) {
	cursor, err := collection.Find(ctx, filter, opts...)
	if err != nil {
		return nil, fmt.Errorf("find progression records in %s: %w", collection.Name(), err)
	}
	var records []platformmongo.Envelope[T]
	if err := cursor.All(ctx, &records); err != nil {
		return nil, fmt.Errorf("decode progression records in %s: %w", collection.Name(), err)
	}
	return records, nil
}
