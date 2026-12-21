package equipment

func (item Equipment) Detail() map[string]any {
	result := make(map[string]any, len(item))
	for key, value := range item {
		if key != "image_asset" {
			result[key] = value
		}
	}
	if text, ok := result["description"].(string); ok {
		result["description"] = []string{text}
	}
	for group, fields := range map[string][]string{
		"weapon":    {"weapon_category", "weapon_range", "category_range", "damage", "two_handed_damage", "range", "throw_range", "properties", "mastery", "ammunition"},
		"armor":     {"armor_category", "armor_class", "str_minimum", "stealth_disadvantage", "don_time", "doff_time"},
		"tool":      {"tool_category", "ability", "craft", "utilize"},
		"vehicle":   {"vehicle_category", "speed", "capacity"},
		"container": {"storage", "contents"},
	} {
		values := make(map[string]any)
		for _, field := range fields {
			if value, ok := result[field]; ok {
				values[field] = value
				delete(result, field)
			}
		}
		if len(values) > 0 {
			result[group] = values
		}
	}
	return result
}
