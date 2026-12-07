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
