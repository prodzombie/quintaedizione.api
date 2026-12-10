//go:build e2e

// Package sliceacceptance exercises a slice router against imported-shape MongoDB fixtures.
package sliceacceptance

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type record struct {
	Collection string
	Edition    string
	Data       json.RawMessage
}

type scenario struct {
	Name, Edition, Path string
	Seed                []record
	Replace             []record
	Status              int
	Want                json.RawMessage
}

type Router func(*mongo.Database, string) http.Handler

func Run(t *testing.T, router Router) {
	t.Helper()
	RunFile(t, Connect(t), "testdata/detail.json", router)
}

// RunFile replays a slice's frozen fixture through the supplied HTTP router.
func RunFile(t *testing.T, client *mongo.Client, path string, router Router) {
	t.Helper()
	RunFileInLanguage(t, client, path, router, "en")
}

// RunFileInLanguage serves the fixture in the selected language with a decoy in the other.
func RunFileInLanguage(t *testing.T, client *mongo.Client, path string, router Router, language string) {
	otherLanguage := "en"
	if language == "en" {
		otherLanguage = "it"
	}
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var cases []scenario
	if err := json.Unmarshal(content, &cases); err != nil || len(cases) == 0 {
		t.Fatalf("invalid fixture suite: %v", err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			db := client.Database("slice_test_" + uuid.NewString())
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				if err := db.Drop(ctx); err != nil {
					t.Error(err)
				}
			})
			for _, r := range c.Seed {
				if r.Edition != "" {
					put(t, db, r.Edition, language, r, false)
					continue
				}
				other := "5e"
				if c.Edition == other {
					other = "5.5e"
				}
				put(t, db, other, language, r, true)
				put(t, db, c.Edition, otherLanguage, r, true)
				put(t, db, c.Edition, language, r, false)
			}
			handler := router(db, c.Edition)
			request := func() *http.Request {
				req := httptest.NewRequest(http.MethodGet, c.Path, nil)
				req.Header.Set("Accept-Language", language)
				return req
			}
			if len(c.Replace) > 0 {
				// Warm the reader before changing a child document.
				first := httptest.NewRecorder()
				handler.ServeHTTP(first, request())
				if first.Code != http.StatusOK {
					t.Fatalf("initial GET %s returned %d", c.Path, first.Code)
				}
			}
			for _, r := range c.Replace {
				put(t, db, c.Edition, language, r, false)
			}
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, request())
			if res.Code != c.Status {
				t.Fatalf("GET %s: got %d, want %d", c.Path, res.Code, c.Status)
			}
			var got, want any
			if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
				t.Fatalf("invalid response JSON: %v", err)
			}
			if err := json.Unmarshal(c.Want, &want); err != nil {
				t.Fatalf("invalid fixture expectation: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("GET %s\ngot  %s\nwant %s", c.Path, res.Body.Bytes(), c.Want)
			}
		})
	}
}

func put(t *testing.T, db *mongo.Database, edition, language string, r record, decoy bool) {
	t.Helper()
	ctx := t.Context()
	var data bson.M
	if err := bson.UnmarshalExtJSON(r.Data, false, &data); err != nil {
		t.Fatal(err)
	}
	slug, ok := data["slug"].(string)
	if !ok || slug == "" {
		t.Fatal("fixture missing slug")
	}
	if decoy {
		data["name"] = "Out-of-scope fixture"
	}
	key := platformmongo.DocumentKey{Edition: edition, Language: language, Slug: slug}
	collection := db.Collection(r.Collection)
	err := collection.FindOneAndUpdate(ctx, key, bson.M{"$set": bson.M{"data": data}}).Err()
	if err == mongo.ErrNoDocuments {
		id, err := uuid.NewV7()
		if err != nil {
			t.Fatal(err)
		}
		_, err = collection.InsertOne(ctx, platformmongo.Envelope[bson.M]{ID: id.String(), DocumentKey: key, Data: data})
		if err != nil {
			t.Fatal(err)
		}
	} else if err != nil {
		t.Fatal(err)
	}
	var stored platformmongo.Envelope[bson.M]
	if err := collection.FindOne(ctx, key).Decode(&stored); err != nil || stored.Data["slug"] != slug {
		t.Fatalf("fixture readback %s/%s failed: %v", r.Collection, slug, err)
	}
}

// Connect starts or connects to a fixture MongoDB instance for the test's lifetime.
func Connect(t *testing.T) *mongo.Client {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	uri := os.Getenv("SLICE_TEST_MONGODB_URI")
	if strings.TrimSpace(uri) == "" {
		container, err := testcontainers.Run(ctx, "mongo:8.0", testcontainers.WithExposedPorts("27017/tcp"), testcontainers.WithWaitStrategy(wait.ForListeningPort("27017/tcp")))
		if err != nil {
			t.Fatalf("start fixture MongoDB: %v", err)
		}
		testcontainers.CleanupContainer(t, container)
		uri, err = container.Endpoint(ctx, "mongodb")
		if err != nil {
			t.Fatal(err)
		}
	}
	client, err := platformmongo.Connect(ctx, uri)
	if err != nil {
		t.Fatalf("fixture MongoDB unavailable: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := client.Disconnect(ctx); err != nil {
			t.Error(err)
		}
	})
	return client
}
