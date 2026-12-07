//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCGetMonster(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "monsters", "aboleth", bson.M{"slug": "aboleth", "name": "Aboleth", "size": "Large", "speed": bson.M{"swim": "40 ft."}})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewMonstersServiceClient(conn).GetMonster(ctx, &pb.GetMonsterRequest{Slug: "aboleth"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetMonster()
	if detail.GetSlug() != "aboleth" || detail.GetName() != "Aboleth" || detail.GetSize() != "Large" || detail.GetSwimSpeed() != "40 ft." {
		t.Fatalf("GetMonster = %v, want Aboleth with size %q", detail, "Large")
	}
}
