//go:build e2e

package e2e_test

import (
	pb "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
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

func TestE2E_GRPCListClasses(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "classes", "barbarian", bson.M{"slug": "barbarian", "name": "Barbarian"})
	api.insertDocument(t, "spells", "unrelated", bson.M{"slug": "unrelated", "name": "Unrelated"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewClassesServiceClient(conn).ListClasses(ctx, &pb.ListClassesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "barbarian" || items[0].GetName() != "Barbarian" {
		t.Fatalf("ListClasses returned %v, want Barbarian", items)
	}
}

func TestE2E_GRPCListSubclasses(t *testing.T) {
	api.clearCollections(t)
	api.insertClass(t, "barbarian", "Barbarian", 12)
	api.insertClass(t, "wizard", "Wizard", 6)
	api.insertSubclass(t, "berserker", "Berserker", "barbarian")
	api.insertSubclass(t, "evoker", "Evoker", "wizard")
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewClassesServiceClient(conn).ListSubclasses(ctx, &pb.ListSubclassesRequest{ClassSlug: "barbarian"})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "berserker" || items[0].GetName() != "Berserker" {
		t.Fatalf("ListSubclasses returned %v, want Berserker", items)
	}
}

func TestE2E_GRPCListClassesPagination(t *testing.T) {
	api.clearCollections(t)
	for _, slug := range []string{"zulu", "alpha"} {
		api.insertDocument(t, "classes", slug, bson.M{"slug": slug, "name": "Same"})
	}
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewClassesServiceClient(conn)
	checkCatalogPages(t, func(token string) (*pb.ListClassesResponse, error) {
		return client.ListClasses(ctx, &pb.ListClassesRequest{PageSize: 1, PageToken: token})
	})
}

func TestE2E_GRPCListSubclassesPagination(t *testing.T) {
	api.clearCollections(t)
	api.insertClass(t, "barbarian", "Barbarian", 12)
	api.insertClass(t, "wizard", "Wizard", 6)
	api.insertSubclass(t, "unrelated", "Same", "wizard")
	for _, slug := range []string{"zulu", "alpha"} {
		api.insertSubclass(t, slug, "Same", "barbarian")
	}
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewClassesServiceClient(conn)
	checkCatalogPages(t, func(token string) (*pb.ListSubclassesResponse, error) {
		return client.ListSubclasses(ctx, &pb.ListSubclassesRequest{ClassSlug: "barbarian", PageSize: 1, PageToken: token})
	})
}
