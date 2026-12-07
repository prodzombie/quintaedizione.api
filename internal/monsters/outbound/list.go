package outbound

import (
	"fmt"
	"math"
	"net/url"
	"strconv"

	"go.mongodb.org/mongo-driver/v2/bson"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func ListPredicate(query url.Values) (bson.D, error) {
	minimum, err := challengeRating(query, "min_cr")
	if err != nil {
		return nil, err
	}
	maximum, err := challengeRating(query, "max_cr")
	if err != nil {
		return nil, err
	}
	if minimum != nil && maximum != nil && *minimum > *maximum {
		return nil, fmt.Errorf("min_cr must be less than or equal to max_cr")
	}

	var bounds bson.D
	if minimum != nil {
		bounds = append(bounds, bson.E{Key: "$gte", Value: *minimum})
	}
	if maximum != nil {
		bounds = append(bounds, bson.E{Key: "$lte", Value: *maximum})
	}
	predicate := platformmongo.MatchText(query, "type", "data.type")
	if len(bounds) > 0 {
		predicate = append(predicate, bson.E{Key: "data.challenge_rating", Value: bounds})
	}
	return predicate, nil
}

func challengeRating(query url.Values, parameter string) (*float64, error) {
	if !query.Has(parameter) {
		return nil, nil
	}
	rating, err := strconv.ParseFloat(query.Get(parameter), 64)
	if err != nil || math.IsNaN(rating) || math.IsInf(rating, 0) || rating < 0 {
		return nil, fmt.Errorf("%s must be a finite nonnegative number", parameter)
	}
	return &rating, nil
}
