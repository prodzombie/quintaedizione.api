package outbound

import (
	"net/url"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func ListPredicate(q url.Values) (bson.D, error) {
	value := q.Get("size")
	if value == "" {
		return nil, nil
	}
	return bson.D{{Key: "$or", Value: bson.A{
		bson.D{{Key: "data.size", Value: value}},
		bson.D{{Key: "data.size_options.from.options.size", Value: value}},
	}}}, nil
}
