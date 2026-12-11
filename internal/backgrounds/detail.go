package backgrounds

func (b Background) Detail() map[string]any {
	result := map[string]any{"slug": b.Slug, "name": b.Name}
	benefits := make(map[string]any)
	if b.StartingProficiencies != nil {
		benefits["starting_proficiencies"] = b.StartingProficiencies
	}
	if b.LanguageOptions != nil {
		benefits["language_options"] = b.LanguageOptions
	}
	if b.Feature != nil {
		benefits["feature"] = b.Feature
	}
	if b.AbilityScores != nil {
		benefits["ability_scores"] = b.AbilityScores
	}
	if b.Feat != nil {
		benefits["feat"] = b.Feat
	}
	if b.Proficiencies != nil {
		benefits["proficiencies"] = b.Proficiencies
	}
	if b.ProficiencyChoices != nil {
		benefits["proficiency_choices"] = b.ProficiencyChoices
	}
	if len(benefits) > 0 {
		result["benefits"] = benefits
	}
	startingEquipment := make(map[string]any)
	if b.StartingEquipment != nil {
		startingEquipment["items"] = b.StartingEquipment
	}
	if b.StartingGold != nil {
		startingEquipment["money"] = b.StartingGold
	}
	if b.StartingEquipmentOptions != nil {
		startingEquipment["starting_options"] = b.StartingEquipmentOptions
	}
	if b.EquipmentOptions != nil {
		startingEquipment["options"] = b.EquipmentOptions
	}
	if len(startingEquipment) > 0 {
		result["starting_equipment"] = startingEquipment
	}
	characteristics := make(map[string]any)
	if b.PersonalityTraits != nil {
		characteristics["personality_traits"] = b.PersonalityTraits
	}
	if b.Ideals != nil {
		characteristics["ideals"] = b.Ideals
	}
	if b.Bonds != nil {
		characteristics["bonds"] = b.Bonds
	}
	if b.Flaws != nil {
		characteristics["flaws"] = b.Flaws
	}
	if len(characteristics) > 0 {
		result["characteristics"] = characteristics
	}
	return result
}
