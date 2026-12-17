package backgrounds

type Background struct {
	Slug                     string       `json:"slug" bson:"slug"`
	Name                     string       `json:"name" bson:"name"`
	StartingProficiencies    *[]Reference `json:"starting_proficiencies,omitempty" bson:"starting_proficiencies,omitempty"`
	LanguageOptions          *Choice      `json:"language_options,omitempty" bson:"language_options,omitempty"`
	StartingEquipment        *[]Equipment `json:"starting_equipment,omitempty" bson:"starting_equipment,omitempty"`
	StartingGold             *Money       `json:"starting_gold,omitempty" bson:"starting_gold,omitempty"`
	StartingEquipmentOptions *[]Choice    `json:"starting_equipment_options,omitempty" bson:"starting_equipment_options,omitempty"`
	Feature                  *Feature     `json:"feature,omitempty" bson:"feature,omitempty"`
	PersonalityTraits        *Choice      `json:"personality_traits,omitempty" bson:"personality_traits,omitempty"`
	Ideals                   *Choice      `json:"ideals,omitempty" bson:"ideals,omitempty"`
	Bonds                    *Choice      `json:"bonds,omitempty" bson:"bonds,omitempty"`
	Flaws                    *Choice      `json:"flaws,omitempty" bson:"flaws,omitempty"`
	AbilityScores            *[]Reference `json:"ability_scores,omitempty" bson:"ability_scores,omitempty"`
	Feat                     *Reference   `json:"feat,omitempty" bson:"feat,omitempty"`
	Proficiencies            *[]Reference `json:"proficiencies,omitempty" bson:"proficiencies,omitempty"`
	ProficiencyChoices       *[]Choice    `json:"proficiency_choices,omitempty" bson:"proficiency_choices,omitempty"`
	EquipmentOptions         *[]Choice    `json:"equipment_options,omitempty" bson:"equipment_options,omitempty"`
}

type Reference struct {
	Slug string `json:"slug" bson:"slug"`
	Name string `json:"name" bson:"name"`
	Note string `json:"note,omitempty" bson:"note,omitempty"`
}

type Equipment struct {
	Equipment Reference `json:"equipment" bson:"equipment"`
	Quantity  int       `json:"quantity" bson:"quantity"`
}

type Money struct {
	Quantity int    `json:"quantity" bson:"quantity"`
	Unit     string `json:"unit" bson:"unit"`
}

type Feature struct {
	Name        string   `json:"name" bson:"name"`
	Description []string `json:"description" bson:"desc"`
}

type Choice struct {
	Description *string   `json:"description,omitempty" bson:"desc"`
	Choose      int       `json:"choose" bson:"choose"`
	Type        string    `json:"type" bson:"type"`
	From        OptionSet `json:"from" bson:"from"`
}

type OptionSet struct {
	Type              string     `json:"option_set_type" bson:"option_set_type"`
	EquipmentCategory *Reference `json:"equipment_category,omitempty" bson:"equipment_category,omitempty"`
	ResourceListURL   *string    `json:"resource_list_url,omitempty" bson:"resource_list_url,omitempty"`
	Options           *[]Option  `json:"options,omitempty" bson:"options,omitempty"`
}

type Option struct {
	Type        string       `json:"option_type" bson:"option_type"`
	Description *string      `json:"description,omitempty" bson:"desc"`
	Alignments  *[]Reference `json:"alignments,omitempty" bson:"alignments,omitempty"`
	Choice      *Choice      `json:"choice,omitempty" bson:"choice,omitempty"`
	Count       *int         `json:"count,omitempty" bson:"count,omitempty"`
	Item        *Reference   `json:"item,omitempty" bson:"item,omitempty"`
	Items       *[]Option    `json:"items,omitempty" bson:"items,omitempty"`
	OfKind      string       `json:"of_kind,omitempty" bson:"of_kind,omitempty"`
	Of          *Reference   `json:"of,omitempty" bson:"of,omitempty"`
	String      *string      `json:"string,omitempty" bson:"string,omitempty"`
	Unit        *string      `json:"unit,omitempty" bson:"unit,omitempty"`
}
