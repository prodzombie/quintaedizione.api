//go:build e2e

package e2e_test

import (
	"testing"

	featsv1 "github.com/prodzombie/quintaedizione.api/api/proto/feats/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCGetFeat(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "feats", "alert", bson.M{
		"slug": "alert", "name": "Alert", "type": "origin",
	})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := featsv1.NewFeatsServiceClient(conn).GetFeat(ctx, &featsv1.GetFeatRequest{Slug: "alert"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetFeat()
	if got.GetSlug() != "alert" || got.GetName() != "Alert" || got.GetType() != "origin" {
		t.Fatalf("GetFeat returned %v", got)
	}
}

func TestE2E_GRPCListFeats(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "feats", "alert", bson.M{"slug": "alert", "name": "Alert"})
	api.insertClass(t, "barbarian", "Barbarian", 12)
	ctx, conn := newCatalogGRPCClient(t)
	response, err := featsv1.NewFeatsServiceClient(conn).ListFeats(ctx, &featsv1.ListFeatsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "alert" || items[0].GetName() != "Alert" {
		t.Fatalf("ListFeats returned %v", items)
	}
}

func TestE2E_GRPCListFeatsContinuesAcrossEqualNames(t *testing.T) {
	api.clearCollections(t)
	for _, slug := range []string{"beta", "alpha"} {
		api.insertDocument(t, "feats", slug, bson.M{"slug": slug, "name": "Same"})
	}
	ctx, conn := newCatalogGRPCClient(t)
	client := featsv1.NewFeatsServiceClient(conn)
	first, err := client.ListFeats(ctx, &featsv1.ListFeatsRequest{PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.GetItems()) != 1 || first.GetItems()[0].GetSlug() != "alpha" || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, want alpha and a continuation token", first)
	}
	second, err := client.ListFeats(ctx, &featsv1.ListFeatsRequest{PageSize: 1, PageToken: first.GetNextPageToken()})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.GetItems()) != 1 || second.GetItems()[0].GetSlug() != "beta" || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, want beta and no continuation token", second)
	}
}
