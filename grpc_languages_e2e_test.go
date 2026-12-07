//go:build e2e

package e2e_test

import (
	"testing"

	languagesv1 "github.com/prodzombie/quintaedizione.api/api/proto/languages/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCGetLanguage(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "languages", "common", bson.M{
		"slug": "common", "name": "Common", "is_rare": false,
	})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := languagesv1.NewLanguagesServiceClient(conn).GetLanguage(ctx, &languagesv1.GetLanguageRequest{Slug: "common"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetLanguage()
	if got.GetSlug() != "common" || got.GetName() != "Common" || got.IsRare == nil || got.GetIsRare() != false {
		t.Fatalf("GetLanguage returned %v", got)
	}
}

func TestE2E_GRPCListLanguages(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "languages", "common", bson.M{"slug": "common", "name": "Common"})
	api.insertClass(t, "barbarian", "Barbarian", 12)
	ctx, conn := newCatalogGRPCClient(t)
	response, err := languagesv1.NewLanguagesServiceClient(conn).ListLanguages(ctx, &languagesv1.ListLanguagesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "common" || items[0].GetName() != "Common" {
		t.Fatalf("ListLanguages returned %v", items)
	}
}
