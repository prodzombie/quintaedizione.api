//go:build e2e

package e2e_test

import (
	pb "github.com/prodzombie/quintaedizione.api/api/proto/alignments/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
	"testing"
)

func TestE2E_GRPCAlignmentDetail(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "alignments", "lawful-good", bson.M{"slug": "lawful-good", "name": "Lawful Good", "abbreviation": "LG"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewAlignmentsServiceClient(conn).GetAlignment(ctx, &pb.GetAlignmentRequest{Slug: "lawful-good"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetAlignment()
	if detail.GetSlug() != "lawful-good" || detail.GetName() != "Lawful Good" || detail.GetAbbreviation() != "LG" {
		t.Fatalf("GetAlignment returned %v", detail)
	}
}
