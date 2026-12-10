package outbound

import (
	"context"
	"errors"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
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

func (r *MongoRepository) GetByID(ctx context.Context, id, language string) (*classes.Class, error) {
	filter := platformmongo.DocumentKey{Edition: r.edition, Language: language, Slug: id}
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

func (r *MongoRepository) List(ctx context.Context, filter classes.ClassesListFilter) ([]classes.Class, bool, error) {
	result := make([]classes.Class, 0)
	if !platformmongo.IncludesSource(r.edition, filter.Sources) {
		return result, false, nil
	}

	query := platformmongo.ListQuery(ctx, r.edition, filter.ListFilter)
	if filter.SavingThrow != "" {
		query = append(query, bson.E{Key: "data.saving_throws.slug", Value: filter.SavingThrow})
	}
	page := shared.CursorListFilter{ListFilter: filter.ListFilter, After: filter.After}
	records, hasMore, err := platformmongo.FindPage[platformmongo.Envelope[mongoClassData]](ctx, r.classes, query, page, nil)
	if err != nil {
		return nil, false, fmt.Errorf("list classes from MongoDB: %w", err)
	}
	for _, record := range records {
		result = append(result, decodeClass(record))
	}
	return result, hasMore, nil
}

func (r *MongoRepository) ListSubclasses(ctx context.Context, classID string, filter shared.CursorListFilter) ([]classes.Subclass, bool, error) {
	result := make([]classes.Subclass, 0)
	if !platformmongo.IncludesSource(r.edition, filter.Sources) {
		return result, false, nil
	}

	query := append(platformmongo.ListQuery(ctx, r.edition, filter.ListFilter), bson.E{Key: "data.class.slug", Value: classID})
	records, hasMore, err := platformmongo.FindPage[platformmongo.Envelope[mongoSubclassData]](ctx, r.subclasses, query, filter, nil)
	if err != nil {
		return nil, false, fmt.Errorf("list subclasses from MongoDB: %w", err)
	}
	for _, record := range records {
		result = append(result, decodeSubclass(record))
	}
	return result, hasMore, nil
}

func (r *MongoRepository) GetSubclassByID(ctx context.Context, classID, subclassID string) (*classes.Subclass, error) {
	scope := bson.D{{Key: "edition", Value: r.edition}, {Key: "language", Value: cataloglanguage.FromContext(ctx)}, {Key: "data.class.slug", Value: classID}}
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
