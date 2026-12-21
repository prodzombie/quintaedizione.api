//go:build e2e

package e2e_test

import (
	"encoding/json"
	"net/http"
	"testing"

	catalogv1 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v1"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func TestE2E_GRPCListSpellsContinuation(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "spells", "twin-b", bson.M{"slug": "twin-b", "name": "Twin", "level": 0})
	api.insertDocument(t, "spells", "twin-a-decoy", bson.M{"slug": "twin-a-decoy", "name": "Twin", "level": 1})
	api.insertDocument(t, "spells", "twin-a", bson.M{"slug": "twin-a", "name": "Twin", "level": 0})
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewSpellsServiceClient(conn)
	var cantrip int32
	request := &pb.ListSpellsRequest{PageSize: 1, Level: &cantrip}
	first, err := client.ListSpells(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.GetItems()) != 1 || first.GetItems()[0].GetSlug() != "twin-a" || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, want twin-a and a continuation token", first)
	}
	request.PageToken = first.GetNextPageToken()
	second, err := client.ListSpells(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.GetItems()) != 1 || second.GetItems()[0].GetSlug() != "twin-b" || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, want twin-b and an empty token", second)
	}
}

func TestE2E_GRPCListSpells(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "spells", "acid-arrow", bson.M{"slug": "acid-arrow", "name": "Acid Arrow"})
	api.insertDocument(t, "classes", "fighter", bson.M{"slug": "fighter", "name": "Fighter"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewSpellsServiceClient(conn).ListSpells(ctx, &pb.ListSpellsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "acid-arrow" || items[0].GetName() != "Acid Arrow" {
		t.Fatalf("ListSpells = %v, want only Acid Arrow", items)
	}
}

func TestE2E_GRPCGetSpell(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "spells", "fireball", bson.M{
		"slug": "fireball", "name": "Fireball", "range": "150 feet", "school": bson.M{"slug": "evocation"},
		"dc": bson.M{"dc_type": bson.M{"slug": "dex", "name": "DEX"}, "dc_success": "half"},
	})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewSpellsServiceClient(conn).GetSpell(ctx, &pb.GetSpellRequest{Slug: "fireball"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetSpell()
	if detail.GetSlug() != "fireball" || detail.GetName() != "Fireball" || detail.GetTargeting().GetRange() != "150 feet" || detail.GetSchool().GetSlug() != "evocation" {
		t.Fatalf("GetSpell = %v, want Fireball with range %q", detail, "150 feet")
	}
	want := &pb.Effects{SavingThrow: &pb.Save{
		DcType:    &catalogv1.Reference{Slug: "dex", Name: "DEX"},
		DcSuccess: proto.String("half"),
	}}
	if got := detail.GetEffects(); !proto.Equal(want, got) {
		t.Fatalf("legacy spell effects = %v, want %v", got, want)
	}
}

func TestE2E_GRPCGetSpellConditionalSavingThrows(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "spells", "conditional-save", bson.M{
		"name": "Conditional Save",
		"dc": bson.M{
			"dc_type": bson.M{"slug": "dex", "name": "DEX"}, "dc_success": "half", "trigger": "When cast",
		},
		"additional_saving_throws": bson.A{
			bson.M{"dc_type": bson.M{"slug": "con", "name": "CON"}, "dc_success": "none", "trigger": "On the next turn", "desc": "Avoid the lingering effect"},
			bson.M{"dc_type": bson.M{"slug": "wis", "name": "WIS"}, "trigger": "On entering the area"},
		},
	})
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewSpellsServiceClient(conn)
	response, err := client.GetSpell(ctx, &pb.GetSpellRequest{Slug: "conditional-save"})
	if err != nil {
		t.Fatal(err)
	}
	want := &pb.Effects{
		SavingThrow: &pb.Save{
			DcType:    &catalogv1.Reference{Slug: "dex", Name: "DEX"},
			DcSuccess: proto.String("half"),
			Trigger:   proto.String("When cast"),
		},
		AdditionalSavingThrows: []*pb.Save{
			{
				DcType:      &catalogv1.Reference{Slug: "con", Name: "CON"},
				DcSuccess:   proto.String("none"),
				Trigger:     proto.String("On the next turn"),
				Description: proto.String("Avoid the lingering effect"),
			},
			{
				DcType:  &catalogv1.Reference{Slug: "wis", Name: "WIS"},
				Trigger: proto.String("On entering the area"),
			},
		},
	}
	if got := response.GetSpell().GetEffects(); !proto.Equal(want, got) {
		t.Fatalf("spell effects = %v, want %v", got, want)
	}

	var body json.RawMessage
	api.get(t, "/v1/spells/conditional-save", http.StatusOK, &body)
	var httpDetail pb.Spell
	if err := protojson.Unmarshal(body, &httpDetail); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(response.GetSpell(), &httpDetail) {
		t.Fatalf("HTTP detail %v differs from gRPC detail %v", &httpDetail, response.GetSpell())
	}
}
