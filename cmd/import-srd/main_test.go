package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestImportCanBeRerun(t *testing.T) {
	if testing.Short() {
		t.Skip("requires Docker and MongoDB")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	container, err := testcontainers.Run(ctx, "mongo:8.0",
		testcontainers.WithExposedPorts("27017/tcp"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("27017/tcp")))
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := container.Endpoint(ctx, "mongodb")
	if err != nil {
		t.Fatal(err)
	}
	client, err := mongo.Connect(options.Client().ApplyURI(endpoint))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = client.Disconnect(context.Background()) })

	source := os.DirFS("../../data/srd")
	const database = "srd_test"
	db := client.Database(database)
	classes := db.Collection("classes")
	if _, err := classes.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "edition", Value: 1}, {Key: "language", Value: 1}, {Key: "index", Value: 1}},
		Options: options.Index().SetUnique(true),
	}); err != nil {
		t.Fatal(err)
	}
	legacyKey := platformmongo.DocumentKey{Edition: "5.5e", Language: "en", Slug: "barbarian"}
	legacyID, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	legacyCreatedAt := time.Date(2026, time.December, 6, 0, 0, 0, 0, time.UTC)
	metadata := platformmongo.Metadata{SourceRevision: englishSourceRevision, CreatedAt: legacyCreatedAt, UpdatedAt: legacyCreatedAt}
	if _, err := classes.InsertMany(ctx, []bson.M{
		{
			"_id": legacyID.String(), "edition": legacyKey.Edition, "language": legacyKey.Language,
			"index": legacyKey.Slug, "metadata": metadata,
			"data": bson.M{"index": legacyKey.Slug, "url": "/legacy/barbarian"},
		},
		{
			"_id": "stregone", "edition": legacyKey.Edition, "language": "it", "index": "stregone",
			"metadata": metadata,
			"data":     bson.M{"index": "stregone", "subclasses": bson.A{bson.M{"index": "magia-selvaggia"}}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	type slugData struct {
		Slug string `bson:"slug"`
	}
	firstDocuments := make(map[string]platformmongo.Envelope[slugData])
	for attempt := 1; attempt <= 2; attempt++ {
		if err := run(ctx, endpoint, database, source); err != nil {
			t.Fatalf("import %d: %v", attempt, err)
		}
		var barbarian platformmongo.Envelope[bson.Raw]
		if err := classes.FindOne(ctx, legacyKey).Decode(&barbarian); err != nil {
			t.Fatal(err)
		}
		if barbarian.ID != legacyID.String() {
			t.Fatalf("reimport changed the existing class UUID to %q", barbarian.ID)
		}
		if !barbarian.Metadata.CreatedAt.Equal(legacyCreatedAt) {
			t.Fatalf("reimport changed the existing class creation time to %v", barbarian.Metadata.CreatedAt)
		}
		if _, err := barbarian.Data.LookupErr("url"); err == nil {
			t.Error("reimport retained the class URL")
		}
		subclasses, err := barbarian.Data.Lookup("subclasses").Array().Values()
		if err != nil || len(subclasses) == 0 {
			t.Fatalf("missing subclass references after reimport: %v", err)
		}
		if _, err := subclasses[0].Document().LookupErr("url"); err == nil {
			t.Error("reimport retained the nested subclass URL")
		}
		unlisted, err := classes.FindOne(ctx, bson.M{"_id": "stregone", "slug": "stregone", "index": bson.M{"$exists": false}}).Raw()
		if err != nil {
			t.Fatalf("find migrated class outside the source: %v", err)
		}
		references, err := unlisted.Lookup("data", "subclasses").Array().Values()
		if err != nil || len(references) != 1 || references[0].Document().Lookup("slug").StringValue() != "magia-selvaggia" {
			t.Fatalf("legacy class references were not migrated: %s (%v)", unlisted, err)
		}
		for language, want := range map[string]string{"en": "Barbarian", "it": "Barbaro"} {
			key := platformmongo.DocumentKey{Edition: "5.5e", Language: language, Slug: "barbarian"}
			record, err := classes.FindOne(ctx, key).Raw()
			if err != nil {
				t.Fatalf("find %s barbarian: %v", language, err)
			}
			wantRevision := englishSourceRevision
			if language == "it" {
				wantRevision = "a7b88b0cd4f6424624cf5046c96755652985a27a2d405e30948e44b1f5e1f718"
			}
			if got := record.Lookup("metadata", "sourceRevision").StringValue(); got != wantRevision {
				t.Fatalf("%s source revision = %q, want %q", language, got, wantRevision)
			}
			if got := record.Lookup("data", "name").StringValue(); got != want {
				t.Fatalf("%s barbarian name = %q, want %q", language, got, want)
			}
		}
		octopus, err := db.Collection("monsters").FindOne(ctx, platformmongo.DocumentKey{
			Edition: "5.5e", Language: "en", Slug: "octopus",
		}).Raw()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := octopus.LookupErr("data", "from_pdf"); err == nil {
			t.Fatal("PDF source marker leaked into the public monster data")
		}
		if got := octopus.Lookup("metadata", "sourceRevision").StringValue(); got != "8974902d109d6e63672d7c490bde9ccf052410503d9cfa768237154fbc5e3d87" {
			t.Fatalf("octopus source revision = %q, want the English SRD PDF digest", got)
		}
		for _, dataset := range []string{"5e/en", "5e/it", "5.5e/en", "5.5e/it"} {
			edition, language, _ := strings.Cut(dataset, "/")
			paths, err := fs.Glob(source, dataset+"/*.json")
			if err != nil || len(paths) == 0 {
				t.Fatalf("find %s datasets: %v", edition, err)
			}
			for _, filename := range paths {
				content, err := fs.ReadFile(source, filename)
				if err != nil {
					t.Fatal(err)
				}
				var records []struct {
					Slug string `json:"index"`
					Name string `json:"name"`
				}
				if err := json.Unmarshal(content, &records); err != nil {
					t.Fatal(err)
				}
				name := strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(path.Base(filename), "5e-SRD-"), ".json"))
				collection := db.Collection(name)
				filter := bson.M{"edition": edition, "language": language}
				if edition == "5.5e" && language == "it" && name == "classes" {
					filter["_id"] = bson.M{"$ne": "stregone"}
				}
				count, err := collection.CountDocuments(ctx, filter)
				if err != nil || count != int64(len(records)) {
					t.Fatalf("run %d %s %s count = %d, want %d, error = %v", attempt, edition, name, count, len(records), err)
				}
				filter["slug"] = records[0].Slug
				raw, err := collection.FindOne(ctx, filter).Raw()
				if err != nil {
					t.Fatal(err)
				}
				data, err := bson.MarshalExtJSON(raw.Lookup("data").Document(), false, false)
				if err != nil {
					t.Fatal(err)
				}
				if edition == "5e" && language == "it" {
					const revision = "2ef143b8abeae9558d30b405ea48e2ee9b5d700dd11cd955e6117e61cbddd3f7"
					if got := raw.Lookup("metadata", "sourceRevision").StringValue(); got != revision {
						t.Fatalf("%s source revision = %q, want %q", filename, got, revision)
					}
					if records[0].Name != "" && raw.Lookup("data", "name").StringValue() != records[0].Name {
						t.Fatalf("%s did not import the Italian name %q", filename, records[0].Name)
					}
				}
				if bytes.Contains(data, []byte(`"url":`)) {
					t.Fatalf("%s still contains a URL field", filename)
				}
				if _, err := raw.LookupErr("index"); err == nil || bytes.Contains(data, []byte(`"index":`)) {
					t.Fatalf("%s still contains a legacy index field", filename)
				}
				var doc platformmongo.Envelope[slugData]
				if err := bson.Unmarshal(raw, &doc); err != nil {
					t.Fatal(err)
				}
				id, err := uuid.Parse(doc.ID)
				if err != nil || id.Version() != 7 {
					t.Fatalf("%s has invalid UUIDv7 %q", filename, doc.ID)
				}
				key := platformmongo.DocumentKey{Edition: edition, Language: language, Slug: records[0].Slug}
				if doc.DocumentKey != key || doc.Data.Slug != key.Slug || doc.Metadata.SourceRevision == "" ||
					doc.Metadata.CreatedAt.IsZero() || doc.Metadata.UpdatedAt.IsZero() {
					t.Fatalf("%s has incomplete source data or metadata: %+v", filename, doc)
				}
				if attempt == 1 {
					firstDocuments[filename] = doc
				} else if firstDocuments[filename] != doc {
					t.Fatalf("%s changed identity or metadata on an identical rerun", filename)
				}
			}
		}
	}
}

func TestBackgroundImportRetainsEquipmentDestinations(t *testing.T) {
	for _, test := range []struct{ url, want string }{
		{"/api/2024/equipment-categories/holy-symbols", "equipment-categories"},
		{"/api/2024/equipment/robe", "equipment"},
		{"/api/2024/other/robe", ""},
		{"", ""},
	} {
		item := bson.D{{Key: "option_type", Value: "counted_reference"}, {Key: "of", Value: bson.D{{Key: "url", Value: test.url}}}}
		data := normalizeSourceData(bson.A{item}, "backgrounds").(bson.A)[0].(bson.D)
		got := bson.M{}
		for _, field := range data {
			got[field.Key] = field.Value
		}
		if kind, _ := got["of_kind"].(string); kind != test.want || (test.want == "" && got["of_kind"] != nil) {
			t.Errorf("%s imported as %#v", test.url, data)
		}
		if len(got["of"].(bson.D)) != 0 {
			t.Errorf("URL exposed: %v", got)
		}
	}
}
