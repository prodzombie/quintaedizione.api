package outbound

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestD10SelectsFirstShortFactForNoncombatReferences(t *testing.T) {
	cases := []struct {
		kind                 string
		data                 bson.M
		wantLabel, wantValue string
	}{
		{"classes", bson.M{"hit_die": 12, "desc": "Long prose"}, "Dado vita", "12"},
		{"equipment", bson.M{"cost": "2 mo", "equipment_category": bson.M{"name": "Armi"}}, "Costo", "2 mo"},
		{"rules", bson.M{"category": "Combattimento"}, "Categoria", "Combattimento"},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			facts := quickFacts(tc.kind, tc.data)
			if len(facts) != 1 || facts[0].Label != tc.wantLabel || facts[0].Value != tc.wantValue {
				t.Fatalf("quickFacts = %#v; want %s=%s", facts, tc.wantLabel, tc.wantValue)
			}
		})
	}
}
