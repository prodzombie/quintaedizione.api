//go:build e2e

package app

import (
	"log/slog"
	"net/http"
	"path/filepath"
	"testing"

	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/config"
	"github.com/prodzombie/quintaedizione.api/internal/testutil/sliceacceptance"
)

func TestPublishedDetails(t *testing.T) {
	client := sliceacceptance.Connect(t)
	for _, pkg := range []string{
		"backgrounds",
		"damagetypes",
		"conditions",
		"alignments",
		"languages",
		"rules",
		"monsters",
		"spells",
		"poisons",
		"magicitems",
		"equipment",
		"proficiencies",
		"abilities",
		"feats",
		"ancestry",
	} {
		t.Run(pkg, func(t *testing.T) {
			path := filepath.Join("..", pkg, "testdata", "detail.json")
			router := func(db *mongo.Database, edition string) http.Handler {
				cfg := &config.Config{Database: config.DatabaseConfig{Name: db.Name(), Edition: edition}}
				return newApp(db.Client(), cfg, slog.Default()).Router()
			}
			for _, lang := range []string{"en", "it"} {
				t.Run(lang, func(t *testing.T) { sliceacceptance.RunFileInLanguage(t, client, path, router, lang) })
			}
		})
	}
}
