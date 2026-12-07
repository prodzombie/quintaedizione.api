package mongo

import (
	"context"
	"regexp"
	"slices"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Summary struct {
	Slug string `json:"slug" bson:"slug"`
	Name string `json:"name" bson:"name"`
}

func summaryProjection() bson.M {
	return bson.M{"_id": 0, "slug": 1, "name": "$data.name"}
}

func ListAllSummaries(ctx context.Context, collection *mongo.Collection, edition string) ([]Summary, error) {
	query := ListQuery(edition, shared.ListFilter{})
	opts := options.Find().SetProjection(summaryProjection()).
		SetSort(bson.D{{Key: "data.name", Value: 1}, {Key: "slug", Value: 1}})
	cursor, err := collection.Find(ctx, query, opts)
	if err != nil {
		return nil, err
	}
	var summaries []Summary
	if err := cursor.All(ctx, &summaries); err != nil {
		return nil, err
	}
	return summaries, nil
}

func ListSummaries(ctx context.Context, collection *mongo.Collection, edition string, filter shared.CursorListFilter, predicate bson.D) ([]Summary, bool, error) {
	if !IncludesSource(edition, filter.Sources) {
		return []Summary{}, false, nil
	}
	query := ListQuery(edition, filter.ListFilter)
	if len(predicate) > 0 {
		// Isolate domain alternatives from the cursor's top-level $or.
		query = append(query, bson.E{Key: "$and", Value: bson.A{predicate}})
	}
	return FindPage[Summary](ctx, collection, query, filter, summaryProjection())
}

func IncludesSource(edition string, sources []string) bool {
	source := "DND 2024"
	if edition == "5e" {
		source = "DND 2014"
	}
	return len(sources) == 0 || slices.Contains(sources, source)
}

func ListQuery(edition string, filter shared.ListFilter) bson.D {
	query := bson.D{{Key: "edition", Value: edition}, {Key: "language", Value: "en"}}
	if filter.Name != nil {
		query = append(query, bson.E{Key: "data.name", Value: bson.Regex{Pattern: regexp.QuoteMeta(*filter.Name), Options: "i"}})
	}
	return query
}

// FindPage reads one extra record to decide whether the last returned item has a successor.
func FindPage[T any](ctx context.Context, collection *mongo.Collection, query bson.D, filter shared.CursorListFilter, projection bson.M) ([]T, bool, error) {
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
	if projection != nil {
		opts.SetProjection(projection)
	}
	cursor, err := collection.Find(ctx, query, opts)
	if err != nil {
		return nil, false, err
	}
	items := make([]T, 0)
	if err := cursor.All(ctx, &items); err != nil {
		return nil, false, err
	}
	if len(items) > filter.Limit {
		return items[:filter.Limit], true, nil
	}
	return items, false, nil
}
