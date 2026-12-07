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

func TestE2E_GRPCListAlignments(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "alignments", "lawful-good", bson.M{"slug": "lawful-good", "name": "Lawful Good"})
	api.insertDocument(t, "backgrounds", "unrelated", bson.M{"slug": "unrelated", "name": "Unrelated"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewAlignmentsServiceClient(conn).ListAlignments(ctx, &pb.ListAlignmentsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "lawful-good" || items[0].GetName() != "Lawful Good" {
		t.Fatalf("ListAlignments returned %v, want Lawful Good", items)
	}
}

func TestE2E_GRPCListAlignmentsPagination(t *testing.T) {
	api.clearCollections(t)
	for _, slug := range []string{"zulu", "alpha"} {
		api.insertDocument(t, "alignments", slug, bson.M{"slug": slug, "name": "Same"})
	}
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewAlignmentsServiceClient(conn)
	checkCatalogPages(t, func(token string) (*pb.ListAlignmentsResponse, error) {
		return client.ListAlignments(ctx, &pb.ListAlignmentsRequest{PageSize: 1, PageToken: token})
	})
}
