//go:build e2e

package e2e_test

import (
	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

func TestE2E_GRPCSpeciesDetail(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "species", "dragonborn", bson.M{"slug": "dragonborn", "name": "Dragonborn", "speed": 30})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewAncestryServiceClient(conn).GetSpecies(ctx, &pb.GetSpeciesRequest{Slug: "dragonborn"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetSpecies()
	if detail.GetSlug() != "dragonborn" || detail.GetName() != "Dragonborn" || detail.GetSpeed() != 30 {
		t.Fatalf("GetSpecies returned %v", detail)
	}
}

func TestE2E_GRPCListSpecies(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "species", "dragonborn", bson.M{"slug": "dragonborn", "name": "Dragonborn"})
	api.insertDocument(t, "races", "unrelated", bson.M{"slug": "unrelated", "name": "Unrelated"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewAncestryServiceClient(conn).ListSpecies(ctx, &pb.ListSpeciesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "dragonborn" || items[0].GetName() != "Dragonborn" {
		t.Fatalf("ListSpecies returned %v, want Dragonborn", items)
	}
}

func TestE2E_GRPCListRaces(t *testing.T) {
	api.clearCollections(t)
	_, err := api.db.Collection("races").InsertOne(t.Context(), bson.M{"slug": "dwarf", "edition": "5e", "language": "en", "data": bson.M{"slug": "dwarf", "name": "Dwarf", "speed": 25}})
	if err != nil {
		t.Fatal(err)
	}
	api.insertDocument(t, "races", "foreign", bson.M{"slug": "foreign", "name": "Foreign"})
	ctx, conn := newCatalogGRPCClientForEdition(t, "5e")
	response, err := pb.NewAncestryServiceClient(conn).ListRaces(ctx, &pb.ListRacesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "dwarf" || items[0].GetName() != "Dwarf" {
		t.Fatalf("ListRaces returned %v, want Dwarf", items)
	}
}

func TestE2E_GRPCRaceEdition(t *testing.T) {
	api.clearCollections(t)
	_, err := api.db.Collection("races").InsertOne(t.Context(), bson.M{"slug": "dwarf", "edition": "5e", "language": "en", "data": bson.M{"slug": "dwarf", "name": "Dwarf", "speed": 25}})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		edition string
		want    codes.Code
	}{{"5e", codes.OK}, {"5.5e", codes.NotFound}} {
		ctx, conn := newCatalogGRPCClientForEdition(t, test.edition)
		response, err := pb.NewAncestryServiceClient(conn).GetRace(ctx, &pb.GetRaceRequest{Slug: "dwarf"})
		if got := status.Code(err); got != test.want {
			t.Fatalf("GetRace for edition %s returned %v, want %v", test.edition, err, test.want)
		}
		if test.want == codes.OK && (response.GetRace().GetSlug() != "dwarf" || response.GetRace().GetSpeed() != 25) {
			t.Fatalf("GetRace returned %v", response)
		}
	}
}

func TestE2E_GRPCListSpeciesPagination(t *testing.T) {
	api.clearCollections(t)
	for _, slug := range []string{"zulu", "alpha"} {
		api.insertDocument(t, "species", slug, bson.M{"slug": slug, "name": "Same"})
	}
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewAncestryServiceClient(conn)
	checkCatalogPages(t, func(token string) (*pb.ListSpeciesResponse, error) {
		return client.ListSpecies(ctx, &pb.ListSpeciesRequest{PageSize: 1, PageToken: token})
	})
}

func TestE2E_GRPCListRacesPagination(t *testing.T) {
	api.clearCollections(t)
	for _, slug := range []string{"zulu", "alpha"} {
		_, err := api.db.Collection("races").InsertOne(t.Context(), bson.M{"slug": slug, "edition": "5e", "language": "en", "data": bson.M{"slug": slug, "name": "Same"}})
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx, conn := newCatalogGRPCClientForEdition(t, "5e")
	client := pb.NewAncestryServiceClient(conn)
	checkCatalogPages(t, func(token string) (*pb.ListRacesResponse, error) {
		return client.ListRaces(ctx, &pb.ListRacesRequest{PageSize: 1, PageToken: token})
	})
}
