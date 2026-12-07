package outbound

import (
	"net/url"

	"go.mongodb.org/mongo-driver/v2/bson"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func ListPredicate(query url.Values) (bson.D, error) {
	return platformmongo.MatchText(query, "category", "data.equipment_categories.slug"), nil
}
