package spells

import "go.mongodb.org/mongo-driver/v2/bson"

// Detail projects the normalized edition record without modifying the repository result.
func (s Spell) Detail() map[string]any {
	result := make(map[string]any)
	for _, field := range []string{"slug", "name", "school", "classes", "subclasses", "level", "description", "higher_level"} {
		if value, ok := s[field]; ok {
			result[field] = value
		}
	}
	for _, field := range []string{"description", "higher_level"} {
		if paragraph, ok := result[field].(string); ok {
			result[field] = []string{paragraph}
		}
	}
	group := func(parent map[string]any, name string, fields map[string]string) map[string]any {
		values := make(map[string]any)
		for source, target := range fields {
			if value, ok := s[source]; ok {
				values[target] = value
			}
		}
		if len(values) > 0 {
			parent[name] = values
		}
		return values
	}
	casting := group(result, "casting", map[string]string{"casting_time": "time", "ritual": "ritual"})
	if len(group(casting, "components", map[string]string{"components": "codes", "material": "material"})) > 0 {
		result["casting"] = casting
	}
	group(result, "targeting", map[string]string{"range": "range", "area_of_effect": "area_of_effect"})
	group(result, "duration", map[string]string{"duration": "text", "concentration": "concentration"})
	effects := group(result, "effects", map[string]string{"attack_type": "attack_type", "dc": "saving_throw", "additional_saving_throws": "additional_saving_throws", "damage": "damage", "heal_at_slot_level": "heal_at_slot_level"})
	switch value := effects["damage"].(type) {
	case map[string]any, bson.M, bson.D:
		effects["damage"] = []any{value}
	}
	return result
}
