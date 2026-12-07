//go:build e2e

package e2e_test

import (
	pb "github.com/prodzombie/quintaedizione.api/api/proto/backgrounds/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
	"testing"
)

func TestE2E_GRPCBackgroundDetail(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "backgrounds", "acolyte", bson.M{"slug": "acolyte", "name": "Acolyte", "feat": bson.M{"slug": "magic-initiate", "name": "Magic Initiate"}})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewBackgroundsServiceClient(conn).GetBackground(ctx, &pb.GetBackgroundRequest{Slug: "acolyte"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetBackground()
	if detail.GetSlug() != "acolyte" || detail.GetName() != "Acolyte" || detail.GetFeat().GetSlug() != "magic-initiate" {
		t.Fatalf("GetBackground returned %v", detail)
	}
}

func TestE2E_GRPCListBackgrounds(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "backgrounds", "acolyte", bson.M{"slug": "acolyte", "name": "Acolyte"})
	api.insertDocument(t, "alignments", "unrelated", bson.M{"slug": "unrelated", "name": "Unrelated"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewBackgroundsServiceClient(conn).ListBackgrounds(ctx, &pb.ListBackgroundsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "acolyte" || items[0].GetName() != "Acolyte" {
		t.Fatalf("ListBackgrounds returned %v, want Acolyte", items)
	}
}
