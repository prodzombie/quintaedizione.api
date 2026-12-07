package mongo

import (
	"fmt"
	"net/url"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// ListPredicate translates the query parameters declared by one collection.
type ListPredicate func(url.Values) (bson.D, error)

// MatchText compares a supplied value with a field chosen by the caller.
func MatchText(query url.Values, parameter, field string) bson.D {
	if !query.Has(parameter) {
		return nil
	}
	return bson.D{{Key: field, Value: query.Get(parameter)}}
}

// MatchBool distinguishes absent parameters and fields from an explicit false.
func MatchBool(query url.Values, parameter, field string) (bson.D, error) {
	if !query.Has(parameter) {
		return nil, nil
	}
	switch query.Get(parameter) {
	case "true":
		return bson.D{{Key: field, Value: true}}, nil
	case "false":
		return bson.D{{Key: field, Value: false}}, nil
	default:
		return nil, fmt.Errorf("%s must be true or false", parameter)
	}
}
