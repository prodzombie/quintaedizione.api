//go:build e2e

package e2e_test

import (
	pb "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"testing"
)

func TestE2E_GRPCSubclassDetail(t *testing.T) {
	api.clearCollections(t)
	api.insertClass(t, "barbarian", "Barbarian", 12)
	api.insertSubclass(t, "path-of-the-berserker", "Path of the Berserker", "barbarian")
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewClassesServiceClient(conn).GetSubclass(ctx, &pb.GetSubclassRequest{ClassSlug: "barbarian", Slug: "path-of-the-berserker"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetSubclass()
	if detail.GetSlug() != "path-of-the-berserker" || detail.GetName() != "Path of the Berserker" {
		t.Fatalf("GetSubclass returned %v", detail)
	}
}
