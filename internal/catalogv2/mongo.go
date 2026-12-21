package catalogv2

import (
	"context"
	"encoding/json"
	"fmt"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	searchout "github.com/prodzombie/quintaedizione.api/internal/search/outbound"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func MongoLoader(db *mongo.Database, edition string) Loader {
	return func(ctx context.Context) ([]Record, error) {
		var rows []Record
		for _, kind := range Kinds {
			cursor, err := db.Collection(kind).Find(ctx, bson.M{"edition": edition})
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", kind, err)
			}
			var records []platformmongo.Envelope[bson.M]
			if err = cursor.All(ctx, &records); err != nil {
				return nil, fmt.Errorf("decode %s: %w", kind, err)
			}
			for _, record := range records {
				slug, lang := record.Slug, record.Language
				if slug == "" || (lang != "en" && lang != "it") {
					return nil, fmt.Errorf("invalid identity in %s", kind)
				}
				raw, err := bson.MarshalExtJSON(record.Data, false, false)
				if err != nil {
					return nil, err
				}
				var data map[string]any
				if err = json.Unmarshal(raw, &data); err != nil {
					return nil, err
				}
				if data["image_asset"] != nil {
					delete(data, "image")
				}
				rows = append(rows, Record{Kind: kind, Slug: slug, Language: lang, SourceRevision: record.Metadata.SourceRevision, Data: data, Document: searchout.ProjectSearchDocument(kind, slug, lang, record.Data)})
			}
		}
		return rows, nil
	}
}
