//go:build e2e && queryacceptance

package e2e_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/google/uuid"
	"github.com/prodzombie/quintaedizione.api/internal/app"
	"github.com/prodzombie/quintaedizione.api/internal/config"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type catalogQueryCase struct {
	Edition, Resource, Query string
	Slugs                    []string
	More                     bool
	Limit                    int
	Invalid                  bool
}

func TestCatalogQueries(t *testing.T) {
	uri, err := api.container.Endpoint(t.Context(), "mongodb")
	if err != nil {
		t.Fatal(err)
	}
	db := api.client.Database("query_test_" + uuid.NewString())
	// The root suite owns this disposable container and removes it after the run.
	importer := exec.CommandContext(t.Context(), "go", "run", "./cmd/import-srd")
	importer.Env = append(os.Environ(), "MONGODB_URI="+uri, "MONGODB_DATABASE="+db.Name())
	if output, err := importer.CombinedOutput(); err != nil {
		t.Fatalf("import query acceptance catalog: %v\n%s", err, output)
	}
	routers := make(map[string]http.Handler)
	for _, edition := range []string{"5e", "5.5e"} {
		cfg := &config.Config{Database: config.DatabaseConfig{URI: uri, Name: db.Name(), Edition: edition}}
		server, err := app.New(cfg, slog.Default())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := server.Close(); err != nil {
				t.Error(err)
			}
		})
		routers[edition] = server.Router()
	}
	for _, packet := range []string{"character", "items", "encounters", "reference"} {
		t.Run(packet, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", "catalog_queries", packet+".json"))
			if err != nil {
				t.Fatal(err)
			}
			var cases []catalogQueryCase
			if err := json.Unmarshal(data, &cases); err != nil || len(cases) == 0 {
				t.Fatalf("invalid query packet: %v", err)
			}
			for _, c := range cases {
				t.Run(c.Resource+"/"+c.Edition+"/"+c.Query, func(t *testing.T) {
					router := routers[c.Edition]
					if router == nil {
						t.Fatalf("unknown fixture edition %q", c.Edition)
					}
					checkCatalogQuery(t, router, c)
				})
			}
		})
	}
}

func checkCatalogQuery(t *testing.T, router http.Handler, c catalogQueryCase) {
	t.Helper()
	query, err := url.ParseQuery(c.Query)
	if err != nil {
		t.Fatal(err)
	}
	limit := c.Limit
	if limit == 0 {
		limit = 3
	}
	query.Set("$limit", strconv.Itoa(limit))
	remaining := c.Slugs
	for {
		path := "/v1/" + c.Resource + "?" + query.Encode()
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, path, nil))
		if c.Invalid {
			var body shared.ErrorObject
			if resp.Code != http.StatusBadRequest || json.Unmarshal(resp.Body.Bytes(), &body) != nil ||
				len(body.Errors) == 0 || body.Errors[0].Code != "BAD_REQUEST" {
				t.Fatalf("%s: want structured BAD_REQUEST, got HTTP %d", path, resp.Code)
			}
			return
		}
		var page struct {
			Items      []struct{ Slug string }
			NextCursor string `json:"next_cursor"`
		}
		if resp.Code != http.StatusOK {
			t.Fatalf("%s: HTTP %d: %s", path, resp.Code, resp.Body)
		}
		if err := json.Unmarshal(resp.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		if page.Items == nil {
			t.Fatalf("%s: expected items array", path)
		}
		got := make([]string, len(page.Items))
		for i, item := range page.Items {
			got[i] = item.Slug
		}
		n := min(limit, len(remaining))
		if !slices.Equal(got, remaining[:n]) {
			t.Fatalf("%s: got %v, want %v", path, got, remaining[:n])
		}
		remaining = remaining[n:]
		if (page.NextCursor != "") != (len(remaining) > 0 || c.More) {
			t.Fatalf("%s: unexpected continuation cursor presence", path)
		}
		if len(remaining) == 0 {
			return
		}
		query.Set("$after", page.NextCursor)
	}
}
