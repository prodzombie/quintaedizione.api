package app

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/protobuf/types/known/structpb"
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

func TestCatalogV2KeepsOnlyAssetIdentity(t *testing.T) {
	data, err := structpb.NewStruct(map[string]any{"slug": "goblin", "name": "Goblin", "image_asset": "monsters:goblin"})
	if err != nil {
		t.Fatal(err)
	}
	resource := &pb.CatalogResource{Reference: &pb.Reference{Kind: "monsters", Slug: "goblin"}, Data: data}
	if err := (&App{}).catalogV2Detail(t.Context(), resource); err != nil {
		t.Fatal(err)
	}
	if resource.GetMonster().GetImage() != "" || resource.Data.Fields["image_asset"].GetStringValue() != "monsters:goblin" {
		t.Fatal(resource)
	}
}
