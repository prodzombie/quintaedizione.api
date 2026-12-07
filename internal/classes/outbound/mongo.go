package outbound

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/prodzombie/quintaedizione.api/internal/classes"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type MongoRepository struct {
	classes    *mongo.Collection
	subclasses *mongo.Collection
	levels     *mongo.Collection
	features   *mongo.Collection
	edition    string
}

var _ classes.Repository = (*MongoRepository)(nil)

func NewMongoRepository(db *mongo.Database, edition string) *MongoRepository {
	return &MongoRepository{
		classes: db.Collection("classes"), subclasses: db.Collection("subclasses"), edition: edition,
		levels: db.Collection("levels"), features: db.Collection("features"),
	}
}

type mongoClassData struct {
	Slug        string              `bson:"slug"`
	Name        string              `bson:"name"`
	HitDie      int                 `bson:"hit_die"`
	ClassFields classes.ClassFields `bson:",inline"`
}

type mongoSubclassData struct {
	Slug           string                 `bson:"slug"`
	Name           string                 `bson:"name"`
	SubclassFields classes.SubclassFields `bson:",inline"`
}

func (r *MongoRepository) sourceName() string {
	if r.edition == "5e" {
		return "DND 2014"
	}
	return "DND 2024"
}

func decodeClass(record platformmongo.Envelope[mongoClassData]) classes.Class {
	return classes.Class{
		Slug:        record.Slug,
		Name:        record.Data.Name,
		HitDie:      record.Data.HitDie,
		ClassFields: record.Data.ClassFields,
	}
}

func decodeSubclass(record platformmongo.Envelope[mongoSubclassData]) classes.Subclass {
	return classes.Subclass{
		Slug:           record.Slug,
		Name:           record.Data.Name,
		SubclassFields: record.Data.SubclassFields,
	}
}

func (r *MongoRepository) GetByID(ctx context.Context, id string) (*classes.Class, error) {
	filter := platformmongo.DocumentKey{Edition: r.edition, Language: "en", Slug: id}
	var record platformmongo.Envelope[mongoClassData]
	err := r.classes.FindOne(ctx, filter).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get class %q from MongoDB: %w", id, err)
	}

	result := decodeClass(record)
	return &result, nil
}

func (r *MongoRepository) listFilter(filter shared.ListFilter) bson.D {
	query := bson.D{{Key: "edition", Value: r.edition}, {Key: "language", Value: "en"}}
	if filter.Name != nil {
		query = append(query, bson.E{Key: "data.name", Value: bson.Regex{Pattern: regexp.QuoteMeta(*filter.Name), Options: "i"}})
	}
	return query
}

func (r *MongoRepository) includesSource(filter shared.ListFilter) bool {
	return len(filter.Sources) == 0 ||
		slices.Contains(filter.Sources, r.sourceName())
}

func (r *MongoRepository) List(ctx context.Context, filter classes.ClassesListFilter) ([]classes.Class, bool, error) {
	result := make([]classes.Class, 0)
	if !r.includesSource(filter.ListFilter) {
		return result, false, nil
	}

	query := r.listFilter(filter.ListFilter)
	direction, comparison := 1, "$gt"
	if filter.Sort == shared.SortDesc {
		direction, comparison = -1, "$lt"
	}
	if filter.After != nil {
		query = append(query, bson.E{Key: "$or", Value: bson.A{
			bson.M{"data.name": bson.M{comparison: filter.After.Name}},
			bson.M{"data.name": filter.After.Name, "slug": bson.M{comparison: filter.After.ID}},
		}})
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "data.name", Value: direction}, {Key: "slug", Value: direction}}).
		SetLimit(int64(filter.Limit) + 1)
	cursor, err := r.classes.Find(ctx, query, opts)
	if err != nil {
		return nil, false, fmt.Errorf("list classes from MongoDB: %w", err)
	}
	var records []platformmongo.Envelope[mongoClassData]
	if err := cursor.All(ctx, &records); err != nil {
		return nil, false, fmt.Errorf("decode MongoDB classes: %w", err)
	}
	hasMore := len(records) > filter.Limit
	if hasMore {
		records = records[:filter.Limit]
	}
	for _, record := range records {
		result = append(result, decodeClass(record))
	}
	return result, hasMore, nil
}

func (r *MongoRepository) ListSubclasses(ctx context.Context, classID string, filter shared.ListFilter) ([]classes.Subclass, int, error) {
	result := make([]classes.Subclass, 0)
	if !r.includesSource(filter) {
		return result, 0, nil
	}

	query := append(r.listFilter(filter), bson.E{Key: "data.class.slug", Value: classID})
	total, err := r.subclasses.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, fmt.Errorf("count subclasses from MongoDB: %w", err)
	}
	direction := 1
	if filter.Sort == shared.SortDesc {
		direction = -1
	}
	opts := options.Find().
		SetSort(bson.D{{Key: "data.name", Value: direction}, {Key: "slug", Value: direction}}).
		SetSkip(int64(filter.Offset)).
		SetLimit(int64(filter.Limit))
	cursor, err := r.subclasses.Find(ctx, query, opts)
	if err != nil {
		return nil, 0, fmt.Errorf("list subclasses from MongoDB: %w", err)
	}
	var records []platformmongo.Envelope[mongoSubclassData]
	if err := cursor.All(ctx, &records); err != nil {
		return nil, 0, fmt.Errorf("decode MongoDB subclasses: %w", err)
	}
	for _, record := range records {
		result = append(result, decodeSubclass(record))
	}
	return result, int(total), nil
}

func (r *MongoRepository) GetSubclassByID(ctx context.Context, classID, subclassID string) (*classes.Subclass, error) {
	scope := bson.D{{Key: "edition", Value: r.edition}, {Key: "language", Value: "en"}, {Key: "data.class.slug", Value: classID}}
	filter := append(scope, bson.E{Key: "slug", Value: subclassID})
	var record platformmongo.Envelope[mongoSubclassData]
	err := r.subclasses.FindOne(ctx, filter).Decode(&record)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get subclass %q from MongoDB: %w", subclassID, err)
	}
	result := decodeSubclass(record)
	source, err := r.loadLevels(ctx, append(scope, bson.E{Key: "data.subclass.slug", Value: subclassID}), scope)
	if err != nil {
		return nil, err
	}
	for _, row := range source.Levels {
		level, err := row.Resolve(source.Features)
		if err != nil {
			return nil, err
		}
		result.Levels = append(result.Levels, level)
	}
	return &result, nil
}
