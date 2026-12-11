package inbound

import (
	"encoding/json"
	"testing"

	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestClassChoiceSourceFields(t *testing.T) {
	choice := bson.M{"choose": 1, "type": "proficiencies", "from": bson.M{"option_set_type": "options_array", "options": bson.A{bson.M{
		"option_type": "reference", "item": bson.M{"slug": "skill-athletics", "name": "Athletics"},
		"prerequisites": bson.A{bson.M{"type": "proficiency", "proficiency": bson.M{"slug": "armor", "name": "Armor"}}},
	}}}}
	source, err := bson.Marshal(bson.M{"primary_ability": bson.M{"ability_score_options": choice}})
	if err != nil {
		t.Fatal(err)
	}
	var fields classes.ClassFields
	if err := bson.Unmarshal(source, &fields); err != nil {
		t.Fatal(err)
	}
	value := classDetail(classes.Class{ClassFields: fields})
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var response struct {
		Primary struct {
			Choice struct {
				From struct {
					Options []struct {
						Prerequisites []struct{ Proficiency classes.Reference }
					}
				}
			} `json:"ability_score_options"`
		} `json:"primary_ability"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatal(err)
	}
	options := response.Primary.Choice.From.Options
	if len(options) != 1 || len(options[0].Prerequisites) != 1 || options[0].Prerequisites[0].Proficiency.Slug != "armor" {
		t.Fatalf("source choice requirement missing from %s", data)
	}
}
