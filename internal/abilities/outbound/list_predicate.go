package outbound

import (
	"net/url"

	"go.mongodb.org/mongo-driver/v2/bson"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func SkillListPredicate(q url.Values) (bson.D, error) {
	return platformmongo.MatchText(q, "ability", "data.ability_score.slug"), nil
}
