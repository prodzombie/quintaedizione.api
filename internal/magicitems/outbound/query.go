package outbound

import (
	"net/url"
	"regexp"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func ListPredicate(query url.Values) (bson.D, error) {
	const parameter = "rarity"
	if !query.Has(parameter) {
		return nil, nil
	}
	label := regexp.QuoteMeta(query.Get(parameter))
	label = strings.ReplaceAll(label, "\x00", "\\x00")
	pattern := bson.Regex{Pattern: `\A` + label + `\z`, Options: "i"}
	return bson.D{{Key: "data.rarity.name", Value: pattern}}, nil
}
