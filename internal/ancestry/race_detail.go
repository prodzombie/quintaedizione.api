package ancestry

func (p Parent) RaceDetail() any {
	result := map[string]any{"slug": p.Slug, "name": p.Name, "speed": p.Speed, "traits": p.Traits}
	if p.Subraces != nil {
		result["subraces"] = p.Subraces
	}
	characteristics := make(map[string]any)
	if p.Age != nil {
		characteristics["age"] = p.Age
	}
	if p.Alignment != nil {
		characteristics["alignment"] = p.Alignment
	}
	if p.Size != nil {
		characteristics["size"] = p.Size
	}
	if p.SizeDescription != nil {
		characteristics["size_description"] = p.SizeDescription
	}
	if len(characteristics) > 0 {
		result["characteristics"] = characteristics
	}
	abilityBonuses := make(map[string]any)
	if p.AbilityBonuses != nil {
		abilityBonuses["granted"] = p.AbilityBonuses
	}
	if p.AbilityBonusOptions != nil {
		abilityBonuses["options"] = p.AbilityBonusOptions
	}
	if len(abilityBonuses) > 0 {
		result["ability_bonuses"] = abilityBonuses
	}
	languages := make(map[string]any)
	if p.Languages != nil {
		languages["granted"] = p.Languages
	}
	if p.LanguageOptions != nil {
		languages["options"] = p.LanguageOptions
	}
	if p.LanguageDescription != nil {
		languages["description"] = p.LanguageDescription
	}
	if len(languages) > 0 {
		result["languages"] = languages
	}
	return result
}
