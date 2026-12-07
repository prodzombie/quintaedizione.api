package ancestry

type Parent struct {
	Slug                string            `json:"slug" bson:"slug"`
	Name                string            `json:"name" bson:"name"`
	Speed               int               `json:"speed" bson:"speed"`
	Size                *string           `json:"size,omitempty" bson:"size,omitempty"`
	SizeDescription     *string           `json:"size_description,omitempty" bson:"size_description,omitempty"`
	SizeOptions         *Choice           `json:"size_options,omitempty" bson:"size_options,omitempty"`
	Type                *string           `json:"type,omitempty" bson:"type,omitempty"`
	Age                 *string           `json:"age,omitempty" bson:"age,omitempty"`
	Alignment           *string           `json:"alignment,omitempty" bson:"alignment,omitempty"`
	AbilityBonuses      *[]AbilityBonus   `json:"ability_bonuses,omitempty" bson:"ability_bonuses,omitempty"`
	AbilityBonusOptions *Choice           `json:"ability_bonus_options,omitempty" bson:"ability_bonus_options,omitempty"`
	Languages           *[]Reference      `json:"languages,omitempty" bson:"languages,omitempty"`
	LanguageDescription *string           `json:"language_desc,omitempty" bson:"language_desc,omitempty"`
	LanguageOptions     *Choice           `json:"language_options,omitempty" bson:"language_options,omitempty"`
	Traits              []Reference       `json:"traits" bson:"traits"`
	Subraces            *[]ChildReference `json:"subraces,omitempty" bson:"subraces,omitempty"`
	Subspecies          *[]ChildReference `json:"subspecies,omitempty" bson:"subspecies,omitempty"`
}

type Child struct {
	Slug           string          `json:"slug" bson:"slug"`
	Name           string          `json:"name" bson:"name"`
	Race           *Reference      `json:"race,omitempty" bson:"race,omitempty"`
	Species        *Reference      `json:"species,omitempty" bson:"species,omitempty"`
	Description    *string         `json:"description,omitempty" bson:"desc"`
	AbilityBonuses *[]AbilityBonus `json:"ability_bonuses,omitempty" bson:"ability_bonuses,omitempty"`
	RacialTraits   *[]Reference    `json:"racial_traits,omitempty" bson:"racial_traits,omitempty"`
	DamageType     *Reference      `json:"damage_type,omitempty" bson:"damage_type,omitempty"`
	Traits         *[]Reference    `json:"traits,omitempty" bson:"traits,omitempty"`
}

type Reference struct {
	Slug  string `json:"slug" bson:"slug"`
	Name  string `json:"name" bson:"name"`
	Level *int   `json:"level,omitempty" bson:"level,omitempty"`
}

type ChildReference struct {
	Slug   string `json:"slug" bson:"slug"`
	Name   string `json:"name" bson:"name"`
	Detail *Child `json:"detail,omitempty" bson:"-"`
}

type AbilityBonus struct {
	AbilityScore Reference `json:"ability_score" bson:"ability_score"`
	Bonus        int       `json:"bonus" bson:"bonus"`
}

type Choice struct {
	Description *string   `json:"description,omitempty" bson:"desc"`
	Choose      int       `json:"choose" bson:"choose"`
	Type        string    `json:"type" bson:"type"`
	From        OptionSet `json:"from" bson:"from"`
}

type OptionSet struct {
	Type    string   `json:"option_set_type" bson:"option_set_type"`
	Options []Option `json:"options" bson:"options"`
}

type Option struct {
	Type         string     `json:"option_type" bson:"option_type"`
	Item         *Reference `json:"item,omitempty" bson:"item,omitempty"`
	AbilityScore *Reference `json:"ability_score,omitempty" bson:"ability_score,omitempty"`
	Bonus        *int       `json:"bonus,omitempty" bson:"bonus,omitempty"`
	Size         *string    `json:"size,omitempty" bson:"size,omitempty"`
}
