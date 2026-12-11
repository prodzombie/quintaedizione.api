package monsters

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestDecodeTypedIdentityAndClassification(t *testing.T) {
	data, err := bson.Marshal(bson.M{
		"slug": "fire-elemental", "name": "Fire Elemental", "size": "Large",
		"type": "elemental", "subtype": "fire", "challenge_rating": 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	var got MonsterDetail
	if err := bson.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Slug != "fire-elemental" || got.Name != "Fire Elemental" || got.Size != "Large" || got.Type != "elemental" || got.Subtype == nil || *got.Subtype != "fire" || got.ChallengeRating != 5 {
		t.Fatalf("decoded monster = %+v, want typed identity and classification", got)
	}

	data, err = bson.Marshal(bson.M{"type": "beast", "challenge_rating": 0})
	if err != nil {
		t.Fatal(err)
	}
	var withoutSubtype MonsterDetail
	if err := bson.Unmarshal(data, &withoutSubtype); err != nil {
		t.Fatal(err)
	}
	if withoutSubtype.Subtype != nil || withoutSubtype.ChallengeRating != 0 {
		t.Fatalf("omitted subtype and zero CR = %+v, want absent subtype and zero CR", withoutSubtype)
	}
}
