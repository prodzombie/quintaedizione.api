package main

import (
	"go.mongodb.org/mongo-driver/v2/bson"
	"testing"
)

func TestLegacyBackgroundMigrationRetainsEquipmentDestinations(t *testing.T) {
	for _, test := range []struct{ url, want string }{
		{"/api/2024/equipment-categories/holy-symbols", "equipment-categories"},
		{"/api/2024/equipment/robe", "equipment"},
		{"/api/2024/other/robe", ""},
		{"", ""},
	} {
		item := bson.D{{Key: "option_type", Value: "counted_reference"}, {Key: "of", Value: bson.D{{Key: "url", Value: test.url}}}}
		data := normalizeLegacyData(bson.A{item}, "backgrounds").(bson.A)[0].(bson.D)
		got := bson.M{}
		for _, field := range data {
			got[field.Key] = field.Value
		}
		if kind, _ := got["of_kind"].(string); kind != test.want || (test.want == "" && got["of_kind"] != nil) {
			t.Errorf("%s imported as %#v", test.url, data)
		}
		if len(got["of"].(bson.D)) != 0 {
			t.Errorf("URL exposed: %v", got)
		}
	}
}

func TestLegacyMonsterSpellLinkFormat(t *testing.T) {
	for _, url := range []string{
		"/other/spells/light", "/api/2014/spells/light?foo=bar",
		"/api/2014/spells/", "/api/2014/monsters/light", "/api/2014/spells/../light",
	} {
		got := normalizeLegacyData(bson.D{{Key: "url", Value: url}}, "monsters").(bson.D)
		if len(got) != 0 {
			t.Errorf("unexpected reference from %q: %v", url, got)
		}
	}
	for _, key := range []string{"slug", "index"} {
		ref := bson.D{{Key: "url", Value: "/api/2014/spells/light"}, {Key: key, Value: "daylight"}}
		got := normalizeLegacyData(ref, "monsters").(bson.D)
		if len(got) != 1 || got[0].Key != "slug" || got[0].Value != "daylight" {
			t.Errorf("expected a single explicit identifier, got %v", got)
		}
	}
}
