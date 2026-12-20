package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"path"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

const englishSourceRevision = "75565106d205109da2e37d3a173f27946b15e75f"

// SHA-256 of the Italian SRD PDFs linked in data/srd/README.md.
const italian2014SourceRevision = "2ef143b8abeae9558d30b405ea48e2ee9b5d700dd11cd955e6117e61cbddd3f7"
const italian2024SourceRevision = "a7b88b0cd4f6424624cf5046c96755652985a27a2d405e30948e44b1f5e1f718"

type sourceDataset struct {
	edition  string
	language string
	revision string
}

// Upstream and PDF-derived entries can coexist in one English collection.
// Italian collections already use their edition's PDF hash throughout.
func (d sourceDataset) recordRevision(fromPDF bool) string {
	if d.language == "en" && fromPDF {
		switch d.edition {
		case "5e":
			return "2504d2a0abb0a4d491a939be4f17910a2dde0312570ab8d208080225ccf0a1f0"
		case "5.5e":
			return "8974902d109d6e63672d7c490bde9ccf052410503d9cfa768237154fbc5e3d87"
		}
	}
	return d.revision
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Getenv("MONGODB_URI"), os.Getenv("MONGODB_DATABASE"), os.DirFS("data/srd")); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, uri, database string, source fs.FS) error {
	if uri == "" || database == "" {
		return errors.New("set MONGODB_URI and MONGODB_DATABASE before importing")
	}
	startupCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	client, err := platformmongo.Connect(startupCtx, uri)
	cancel()
	if err != nil {
		return err
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(ctx)
	}()
	return importSRD(ctx, source, client.Database(database))
}

func importSRD(ctx context.Context, source fs.FS, db *mongo.Database) error {
	for _, dataset := range []sourceDataset{
		{"5e", "en", englishSourceRevision},
		{"5e", "it", italian2014SourceRevision},
		{"5.5e", "en", englishSourceRevision},
		{"5.5e", "it", italian2024SourceRevision},
	} {
		paths, err := fs.Glob(source, path.Join(dataset.edition, dataset.language, "5e-SRD-*.json"))
		if err != nil {
			return err
		}
		if len(paths) == 0 {
			return fmt.Errorf("no SRD files found for %s/%s", dataset.edition, dataset.language)
		}
		for _, filename := range paths {
			name := strings.TrimSuffix(strings.TrimPrefix(path.Base(filename), "5e-SRD-"), ".json")
			if err := importCollection(ctx, source, filename, dataset, db.Collection(strings.ToLower(name))); err != nil {
				return fmt.Errorf("import %s: %w", filename, err)
			}
		}
	}
	return nil
}

func importCollection(ctx context.Context, source fs.FS, filename string, dataset sourceDataset, collection *mongo.Collection) error {
	content, err := fs.ReadFile(source, filename)
	if err != nil {
		return err
	}
	var records []json.RawMessage
	if err := json.Unmarshal(content, &records); err != nil {
		return err
	}
	models := make([]mongo.WriteModel, 0, len(records))
	seen := make(map[string]bool, len(records))
	for _, record := range records {
		var identity struct {
			Slug    string `json:"index"`
			FromPDF bool   `json:"from_pdf"`
		}
		if err := json.Unmarshal(record, &identity); err != nil {
			return err
		}
		if identity.Slug == "" || seen[identity.Slug] {
			return fmt.Errorf("empty or duplicate source slug %q", identity.Slug)
		}
		seen[identity.Slug] = true
		var data bson.D
		if err := bson.UnmarshalExtJSON(record, false, &data); err != nil {
			return fmt.Errorf("%s: %w", identity.Slug, err)
		}
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		if collection.Name() == "proficiencies" {
			var subject struct {
				Reference struct{ URL string }
			}
			if err := json.Unmarshal(record, &subject); err != nil {
				return err
			}
			if subject.Reference.URL != "" {
				data = append(data, bson.E{Key: "subject_kind", Value: path.Base(path.Dir(subject.Reference.URL))})
			}
		}
		if collection.Name() == "equipment-categories" {
			for _, field := range data {
				if field.Key != "equipment" {
					continue
				}
				members, ok := field.Value.(bson.A)
				if !ok {
					return fmt.Errorf("%s: expected equipment array", identity.Slug)
				}
				for _, member := range members {
					ref, ok := member.(bson.D)
					if !ok {
						return fmt.Errorf("%s: expected equipment reference", identity.Slug)
					}
					for i, entry := range ref {
						if entry.Key == "url" {
							url, ok := entry.Value.(string)
							if !ok {
								return fmt.Errorf("%s: invalid equipment reference URL", identity.Slug)
							}
							ref[i] = bson.E{Key: "kind", Value: path.Base(path.Dir(url))}
						}
					}
				}
			}
		}
		revision := dataset.recordRevision(identity.FromPDF)
		dataLiteral := bson.M{"$literal": normalizeSourceData(data, collection.Name())}
		unchanged := bson.M{"$and": bson.A{
			bson.M{"$eq": bson.A{"$data", dataLiteral}},
			bson.M{"$eq": bson.A{"$metadata.sourceRevision", revision}},
		}}
		update := mongo.Pipeline{bson.D{{Key: "$set", Value: bson.M{
			"_id":  bson.M{"$ifNull": bson.A{"$_id", id.String()}},
			"data": dataLiteral,
			"metadata": bson.M{
				"sourceRevision": revision,
				"createdAt":      bson.M{"$ifNull": bson.A{"$metadata.createdAt", "$$NOW"}},
				"updatedAt":      bson.M{"$cond": bson.A{unchanged, "$metadata.updatedAt", "$$NOW"}},
			},
		}}}}
		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(platformmongo.DocumentKey{Edition: dataset.edition, Language: dataset.language, Slug: identity.Slug}).
			SetUpdate(update).
			SetUpsert(true))
	}
	if err := migrateCollectionSlugs(ctx, collection); err != nil {
		return err
	}
	if len(models) == 0 {
		return nil
	}
	_, err = collection.BulkWrite(ctx, models)
	return err
}

func normalizeSourceData(value any, collection string) any {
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
				// The collection in the source URL distinguishes an equipment
				// choice from a category. The URL itself stays out of the import.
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
			value[i].Value = normalizeSourceData(value[i].Value, collection)
		}
		return value
	case bson.A:
		for i := range value {
			value[i] = normalizeSourceData(value[i], collection)
		}
		return value
	default:
		return value
	}
}

// Some monster spell lists identify a spell only by its catalog URL.
// Recover that identifier before discarding URLs, keeping explicit IDs intact.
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
	if path.Base(path.Dir(source)) == "spells" && path.IsAbs(source) && path.Clean(source) == source {
		return append(fields, bson.E{Key: "slug", Value: path.Base(source)})
	}
	return fields
}
