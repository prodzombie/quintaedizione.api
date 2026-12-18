//go:build e2e

package e2e_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func TestA05SpellAreaInventoryStableAfterReimport(t *testing.T) {
	ctx := t.Context()
	name := fmt.Sprintf("%s_a05_%s", api.db.Name(), t.Name())
	db := api.client.Database(name)
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = db.Drop(cleanup)
	})
	uri, err := api.container.Endpoint(ctx, "mongodb")
	if err != nil {
		t.Fatal(err)
	}
	importCatalog := func() {
		t.Helper()
		cmd := exec.CommandContext(ctx, "go", "run", "./cmd/import-srd")
		cmd.Env = append(os.Environ(), "MONGODB_URI="+uri, "MONGODB_DATABASE="+name)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("import catalog: %v: %s", err, output)
		}
	}
	importCatalog()
	first := spellAreaInventory(t, db)
	importCatalog()
	second := spellAreaInventory(t, db)
	if !reflect.DeepEqual(first, second) {
		t.Fatal("spell area inventory changed after reimport")
	}
}

func spellAreaInventory(t *testing.T, db *mongo.Database) map[string]map[string]any {
	t.Helper()
	result := map[string]map[string]any{}
	for _, edition := range []string{"5.5e", "5e"} {
		wantCount := 85
		if edition == "5e" {
			wantCount = 88
		}
		for _, language := range []string{"it", "en"} {
			path := filepath.Join("data", "srd", edition, language, "5e-SRD-Spells.json")
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var records []map[string]any
			if err := json.Unmarshal(data, &records); err != nil {
				t.Fatal(err)
			}
			want := map[string]any{}
			for _, record := range records {
				if area, ok := record["area_of_effect"]; ok {
					want[record["index"].(string)] = normalizeAreaNumbers(t, area)
				}
			}
			if len(want) != wantCount {
				t.Fatalf("%s/%s source area count = %d, want %d", edition, language, len(want), wantCount)
			}
			cursor, err := db.Collection("spells").Find(t.Context(), bson.M{"edition": edition, "language": language})
			if err != nil {
				t.Fatal(err)
			}
			var stored []struct {
				Slug string         `bson:"slug"`
				Data map[string]any `bson:"data"`
			}
			if err := cursor.All(t.Context(), &stored); err != nil {
				t.Fatal(err)
			}
			got := map[string]any{}
			for _, record := range stored {
				if area, ok := record.Data["area_of_effect"]; ok {
					got[record.Slug] = normalizeAreaNumbers(t, area)
				}
			}
			key := edition + "/" + language
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s imported area inventory differs from source", key)
			}
			result[key] = got
		}
	}
	return result
}

func normalizeAreaNumbers(t *testing.T, area any) any {
	t.Helper()
	data, err := json.Marshal(area)
	if err != nil {
		t.Fatal(err)
	}
	var normalized any
	if err := json.Unmarshal(data, &normalized); err != nil {
		t.Fatal(err)
	}
	return normalized
}
