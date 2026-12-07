package outbound

import (
	"fmt"
	"net/url"
	"strconv"

	"go.mongodb.org/mongo-driver/v2/bson"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func ListPredicate(query url.Values) (bson.D, error) {
	predicate := platformmongo.MatchText(query, "class", "data.classes.slug")
	predicate = append(predicate, platformmongo.MatchText(query, "school", "data.school.slug")...)

	if values, ok := query["level"]; ok {
		levels := make([]int, 0, len(values))
		for _, raw := range values {
			level, err := strconv.Atoi(raw)
			if err != nil || level < 0 || level > 9 {
				return nil, fmt.Errorf("level must be an integer from 0 to 9")
			}
			levels = append(levels, level)
		}
		predicate = append(predicate, bson.E{Key: "data.level", Value: bson.D{{Key: "$in", Value: levels}}})
	}

	ritual, err := platformmongo.MatchBool(query, "ritual", "data.ritual")
	if err != nil {
		return nil, err
	}
	return append(predicate, ritual...), nil
}
