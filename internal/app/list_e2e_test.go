//go:build e2e

package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/config"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformhttp "github.com/prodzombie/quintaedizione.api/internal/platform/http"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	spellsout "github.com/prodzombie/quintaedizione.api/internal/spells/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/testutil/sliceacceptance"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func listApp(t *testing.T, edition string) (*mongo.Database, http.Handler) {
	t.Helper()
	client := sliceacceptance.Connect(t)
	db := client.Database("list_test_" + uuid.NewString())
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := db.Drop(ctx); err != nil {
			t.Error(err)
		}
	})
	cfg := &config.Config{Database: config.DatabaseConfig{Name: db.Name(), Edition: edition}}
	return db, newApp(client, cfg, slog.Default()).Router()
}

func seedSummary(t *testing.T, db *mongo.Database, resource, edition, language, slug, name string) {
	t.Helper()
	_, err := db.Collection(resource).InsertOne(t.Context(), bson.M{
		"_id":     uuid.NewString(),
		"edition": edition, "language": language, "slug": slug,
		"data": bson.M{"slug": slug, "name": name, "description": "Detail only"},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func checkList(t *testing.T, router http.Handler, path string, status int, wantJSON string) {
	t.Helper()
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	if response.Code != status {
		t.Fatalf("%s returned %d, want %d", path, response.Code, status)
	}
	var got, want any
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(wantJSON), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s returned %s, want %s", path, response.Body, wantJSON)
	}
}

func TestSpellListReturnsLocalizedSummaries(t *testing.T) {
	db, router := listApp(t, "5.5e")
	seedSummary(t, db, "spells", "5e", "en", "light", "Old Light")
	seedSummary(t, db, "spells", "5.5e", "it", "light", "Luce")
	seedSummary(t, db, "spells", "5.5e", "en", "light", "Light")
	checkList(t, router, "/v1/spells", 200, `{"items":[{"slug":"light","name":"Light"}]}`)
}

func TestCatalogListContinuesPastTheDefaultPage(t *testing.T) {
	db, _ := listApp(t, "5.5e")
	want := make([]platformmongo.Summary, shared.DefaultLimit+1)
	for i := range want {
		slug := fmt.Sprintf("spell-%04d", i)
		seedSummary(t, db, "spells", "5.5e", "en", slug, "Spell")
		want[i] = platformmongo.Summary{Slug: slug, Name: "Spell"}
	}
	seedSummary(t, db, "spells", "5e", "en", "old-spell", "Spell")
	seedSummary(t, db, "spells", "5.5e", "it", "luce", "Luce")
	read := catalogPageReader(db.Collection("spells"), "5.5e", nil)
	first, token, err := read(t.Context(), 0, "", nil)
	if err != nil || token == "" || !reflect.DeepEqual(first, want[:shared.DefaultLimit]) {
		t.Fatalf("first page = %v, %q, %v", first, token, err)
	}
	last, end, err := read(t.Context(), 0, token, nil)
	if err != nil || end != "" || !reflect.DeepEqual(last, want[shared.DefaultLimit:]) {
		t.Fatalf("last page = %v, %q, %v", last, end, err)
	}
}

func TestCatalogPageRejectsInvalidSpellLevel(t *testing.T) {
	db, _ := listApp(t, "5.5e")
	read := catalogPageReader(db.Collection("spells"), "5.5e", spellsout.ListPredicate)
	_, _, err := read(t.Context(), 1, "", url.Values{"level": {"10"}})
	if err == nil || status.Code(platformgrpc.ReadError(err, "spells", "")) != codes.InvalidArgument {
		t.Fatalf("level 10 returned %v, want InvalidArgument", err)
	}
}

func TestCatalogListReadsItsOwnCollection(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		db, router := listApp(t, edition)
		for _, resource := range []string{
			"ability-scores", "alignments", "backgrounds", "conditions", "damage-types",
			"equipment", "feats", "languages", "magic-items", "monsters", "poisons",
			"proficiencies", "races", "rules", "skills", "species", "spells",
		} {
			t.Run(edition+"/"+resource, func(t *testing.T) {
				path := "/v1/" + resource
				if edition == "5e" && (resource == "poisons" || resource == "species") ||
					edition == "5.5e" && (resource == "races" || resource == "rules") {
					checkList(t, router, path, 200, `{"items":[]}`)
					return
				}
				seedSummary(t, db, resource, edition, "en", "sample", resource)
				checkList(t, router, path, 200, `{"items":[{"slug":"sample","name":"`+resource+`"}]}`)
			})
		}
	}
}

func TestCatalogListMatchesAnyRequestedSource(t *testing.T) {
	db, router := listApp(t, "5e")
	seedSummary(t, db, "spells", "5e", "en", "light", "Light")
	checkList(t, router, "/v1/spells?source=DND+2024", 200, `{"items":[]}`)
	checkList(t, router, "/v1/spells?source=DND+2024&source=DND+2014", 200, `{"items":[{"slug":"light","name":"Light"}]}`)
}

func TestCatalogNameMatchesLiteralFragment(t *testing.T) {
	db, router := listApp(t, "5.5e")
	seedSummary(t, db, "spells", "5.5e", "en", "one", "Mark (A)")
	seedSummary(t, db, "spells", "5.5e", "en", "two", "Mark A")
	checkList(t, router, "/v1/spells?name=%28a%29", 200, `{"items":[{"slug":"one","name":"Mark (A)"}]}`)
}

func TestCatalogCursorContinuesAcrossTiedNames(t *testing.T) {
	db, router := listApp(t, "5e")
	for _, row := range []struct{ slug, name string }{{"b", "Tie"}, {"c", "Zulu"}, {"a", "Tie"}, {"d", "Alpha"}} {
		seedSummary(t, db, "spells", "5e", "en", row.slug, row.name)
	}
	for _, tc := range []struct{ sort, last, first, second string }{
		{"asc", "a", `[{"name":"Alpha","slug":"d"},{"name":"Tie","slug":"a"}]`, `[{"name":"Tie","slug":"b"},{"name":"Zulu","slug":"c"}]`},
		{"desc", "b", `[{"name":"Zulu","slug":"c"},{"name":"Tie","slug":"b"}]`, `[{"name":"Tie","slug":"a"},{"name":"Alpha","slug":"d"}]`},
	} {
		cursor := (platformhttp.Cursor{Name: "Tie", ID: tc.last}).Encode()
		path := "/v1/spells?$limit=2&sort=" + tc.sort
		checkList(t, router, path, 200, `{"items":`+tc.first+`,"next_cursor":"`+cursor+`"}`)
		checkList(t, router, path+"&$after="+cursor, 200, `{"items":`+tc.second+`}`)
	}
}

func TestCatalogListsUseRequestedLanguage(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		db, router := listApp(t, edition)
		resources := []string{"ability-scores", "alignments", "backgrounds", "classes", "conditions", "damage-types", "equipment", "feats", "languages", "magic-items", "monsters", "proficiencies", "skills", "spells"}
		if edition == "5e" {
			resources = append(resources, "races", "rules")
		} else {
			resources = append(resources, "species", "poisons")
		}
		for _, resource := range resources {
			t.Run(edition+"/"+resource, func(t *testing.T) {
				seedSummary(t, db, resource, edition, "en", "sample", "English")
				seedSummary(t, db, resource, edition, "it", "sample", "Italiano")
				for _, tc := range []struct{ header, want string }{{"it-IT", "Italiano"}, {"", "English"}, {"it", "Italiano"}} {
					req := httptest.NewRequest(http.MethodGet, "/v1/"+resource, nil)
					req.Header.Set("Accept-Language", tc.header)
					w := httptest.NewRecorder()
					router.ServeHTTP(w, req)
					var page struct{ Items []platformmongo.Summary }
					if err := json.Unmarshal(w.Body.Bytes(), &page); err != nil || w.Code != 200 || len(page.Items) != 1 || page.Items[0].Name != tc.want {
						t.Fatalf("language %q: %d %s", tc.header, w.Code, w.Body.String())
					}
				}
			})
		}
	}
}

func TestHTTPContinuationRequiresOriginalLanguage(t *testing.T) {
	db, router := listApp(t, "5e")
	for _, resource := range []string{"spells", "classes"} {
		t.Run(resource, func(t *testing.T) {
			seedSummary(t, db, resource, "5e", "it", "a", "Alfa")
			seedSummary(t, db, resource, "5e", "it", "b", "Beta")
			path := "/v1/" + resource + "?$limit=1"
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Accept-Language", "it")
			first := httptest.NewRecorder()
			router.ServeHTTP(first, req)
			var page platformhttp.Page[platformmongo.Summary]
			if err := json.Unmarshal(first.Body.Bytes(), &page); err != nil || page.NextCursor == "" {
				t.Fatalf("first page = %s", first.Body.String())
			}
			path += "&$after=" + page.NextCursor
			next := httptest.NewRecorder()
			router.ServeHTTP(next, httptest.NewRequest(http.MethodGet, path, nil))
			if next.Code != http.StatusBadRequest {
				t.Errorf("English request with Italian cursor returned %d", next.Code)
			}
			req = httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set("Accept-Language", "it")
			next = httptest.NewRecorder()
			router.ServeHTTP(next, req)
			if err := json.Unmarshal(next.Body.Bytes(), &page); err != nil || next.Code != 200 || len(page.Items) != 1 || page.Items[0].Slug != "b" {
				t.Errorf("Italian continuation = %d %s", next.Code, next.Body.String())
			}
		})
	}
}

func TestCatalogLanguagePreflight(t *testing.T) {
	client := sliceacceptance.Connect(t)
	cfg := &config.Config{}
	cfg.CORS.AllowedOrigins = []string{"https://example.test"}
	cfg.CORS.AllowedMethods = []string{"GET"}
	router := newApp(client, cfg, slog.Default()).Router()
	req := httptest.NewRequest(http.MethodOptions, "/v1/spells", nil)
	req.Header.Set("Origin", "https://example.test")
	req.Header.Set("Access-Control-Request-Method", "GET")
	req.Header.Set("Access-Control-Request-Headers", "accept-language")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if !strings.EqualFold(w.Header().Get("Access-Control-Allow-Headers"), "Accept-Language") {
		t.Errorf("allowed headers = %q", w.Header().Get("Access-Control-Allow-Headers"))
	}
}
