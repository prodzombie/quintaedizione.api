package mongo

import "go.mongodb.org/mongo-driver/v2/bson"

// StringField reads a string from a nested record in an edition-specific stat block.
func StringField(document any, key string) string {
	var field any
	switch doc := document.(type) {
	case bson.D:
		for _, element := range doc {
			if element.Key == key {
				field = element.Value
				break
			}
		}
	case bson.M:
		field = doc[key]
	case map[string]any:
		field = doc[key]
	}
	value, _ := field.(string)
	return value
}
