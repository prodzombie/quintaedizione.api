package app

import (
	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/protobuf/types/known/structpb"
	"testing"
)

func TestCatalogV2SpellDetailDoesNotReadLiveRepository(t *testing.T) {
	data, err := structpb.NewStruct(map[string]any{"slug": "light", "name": "Luce", "level": 0.0, "desc": []any{"Illumina."}, "casting_time": "1 azione", "concentration": false})
	if err != nil {
		t.Fatal(err)
	}
	resource := &pb.CatalogResource{Reference: &pb.Reference{Kind: "spells", Slug: "light"}, Data: data}
	if err := (&App{}).catalogV2Detail(t.Context(), resource); err != nil {
		t.Fatal(err)
	}
	if resource.GetSpell().GetName() != "Luce" || resource.GetSpell().GetDescription()[0] != "Illumina." {
		t.Fatalf("spell projection = %v", resource.GetSpell())
	}
}
