package outbound

import (
	"net/url"

	"go.mongodb.org/mongo-driver/v2/bson"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func ListPredicate(q url.Values) (bson.D, error) {
	return platformmongo.MatchText(q, "class", "data.classes.slug"), nil
}
