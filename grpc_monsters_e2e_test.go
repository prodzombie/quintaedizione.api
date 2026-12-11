//go:build e2e

package e2e_test

import (
	"encoding/json"
	"net/http"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	"github.com/prodzombie/quintaedizione.api/internal/monsters"
	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func TestE2E_GRPCListMonstersContinuation(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "monsters", "twin-b", bson.M{"slug": "twin-b", "name": "Twin"})

	api.insertDocument(t, "monsters", "twin-a", bson.M{"slug": "twin-a", "name": "Twin"})
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewMonstersServiceClient(conn)

	request := &pb.ListMonstersRequest{PageSize: 1}
	first, err := client.ListMonsters(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.GetItems()) != 1 || first.GetItems()[0].GetSlug() != "twin-a" || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, want twin-a and a continuation token", first)
	}
	request.PageToken = first.GetNextPageToken()
	second, err := client.ListMonsters(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.GetItems()) != 1 || second.GetItems()[0].GetSlug() != "twin-b" || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, want twin-b and an empty token", second)
	}
}

func TestE2E_GRPCListMonsters(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "monsters", "aboleth", bson.M{"slug": "aboleth", "name": "Aboleth"})
	api.insertDocument(t, "classes", "fighter", bson.M{"slug": "fighter", "name": "Fighter"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewMonstersServiceClient(conn).ListMonsters(ctx, &pb.ListMonstersRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "aboleth" || items[0].GetName() != "Aboleth" {
		t.Fatalf("ListMonsters = %v, want only Aboleth", items)
	}
}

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

func TestE2E_MonsterHTTPAndGRPCParity(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "monsters", "aboleth", bson.M{
		"slug": "aboleth", "name": "Aboleth", "size": "Large", "type": "aberration", "subtype": "aquatic",
		"alignment": "lawful evil", "challenge_rating": 10.0, "hit_points": int32(135), "hit_dice": "18d10",
		"hit_points_roll": "18d10+36", "speed": bson.M{"walk": "10 ft.", "swim": "40 ft."},
		"strength": int32(21), "dexterity": int32(9), "constitution": int32(15), "intelligence": int32(18), "wisdom": int32(15), "charisma": int32(18),
		"armor_class":            bson.A{bson.M{"type": "natural", "value": int32(17), "armor": bson.A{bson.M{"slug": "hide", "name": "Hide Armor"}}}},
		"proficiencies":          bson.A{bson.M{"value": int32(6), "proficiency": bson.M{"slug": "saving-throw-con", "name": "Saving Throw: CON"}}},
		"damage_vulnerabilities": bson.A{"lightning"}, "damage_resistances": bson.A{"cold"}, "damage_immunities": bson.A{"poison"},
		"condition_immunities": bson.A{bson.M{"slug": "frightened", "name": "Frightened", "note": "while underwater"}},
		"senses":               bson.M{"darkvision": "120 ft.", "passive_perception": int32(20)}, "languages": "Deep Speech",
		"proficiency_bonus": int32(4), "xp": int64(5900), "xp_in_lair": int64(10000), "gear": "Pearls",
		"special_abilities": bson.A{bson.M{"name": "Amphibious", "description": "Breathes air and water."}},
		"actions": bson.A{bson.M{
			"name": "Multiattack", "description": "Two tentacle attacks.", "multiattack_type": "actions",
			"actions":        bson.A{bson.M{"action_name": "Tentacle", "count": "2", "type": "melee"}},
			"action_options": bson.M{"choose": int32(1), "type": "action", "from": bson.M{"option_set_type": "options_array", "options": bson.A{bson.M{"option_type": "action", "action_name": "Bite", "count": "1", "type": "melee"}}}},
			"damage": bson.A{bson.M{
				"choose": int32(1), "type": "damage",
				"from": bson.M{"option_set_type": "options_array", "options": bson.A{bson.M{"option_type": "damage", "damage_dice": "2d6+5", "damage_type": bson.M{"slug": "bludgeoning", "name": "Bludgeoning"}}}},
			}},
			"dc":           bson.M{"dc_type": bson.M{"slug": "str", "name": "STR"}, "dc_value": int32(14), "success_type": "none"},
			"spellcasting": bson.M{"modifier": int32(0), "components_required": bson.A{}},
		}},
		"legendary_actions": bson.A{bson.M{"name": "Detect", "description": "Makes a Wisdom check."}},
		"bonus_actions":     bson.A{bson.M{"name": "Withdraw", "description": "Moves away."}},
		"reactions":         bson.A{bson.M{"name": "Parry", "description": "Adds 2 to AC."}},
		"forms":             bson.A{bson.M{"slug": "aboleth-shape", "name": "Aboleth Shape"}},
		"description":       "An ancient aberration.", "image": "/images/aboleth.png",
	})

	var httpMonster monsters.Monster
	api.get(t, "/v1/monsters/aboleth", http.StatusOK, &httpMonster)
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewMonstersServiceClient(conn).GetMonster(ctx, &pb.GetMonsterRequest{Slug: "aboleth"})
	if err != nil {
		t.Fatal(err)
	}
	httpJSON, err := json.Marshal(httpMonster)
	if err != nil {
		t.Fatal(err)
	}
	httpMessage := &pb.Monster{}
	if err := (protojson.UnmarshalOptions{}).Unmarshal(httpJSON, httpMessage); err != nil {
		t.Fatal(err)
	}
	grpcMonster := response.GetMonster()
	httpMessage.SwimSpeed = grpcMonster.GetSwimSpeed()
	if !proto.Equal(httpMessage, grpcMonster) {
		t.Fatalf("HTTP Monster and gRPC Monster differ:\nHTTP: %v\ngRPC: %v", httpMessage, grpcMonster)
	}
}
