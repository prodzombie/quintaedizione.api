package monsters

// MonsterDetail holds the stable typed fields used to classify a monster.
type MonsterDetail struct {
	Slug                  string        `bson:"slug" json:"slug"`
	Name                  string        `bson:"name" json:"name"`
	Size                  string        `bson:"size" json:"size"`
	Type                  string        `bson:"type" json:"type"`
	Subtype               *string       `bson:"subtype,omitempty" json:"subtype,omitempty"`
	Alignment             string        `bson:"alignment" json:"alignment"`
	ChallengeRating       float64       `bson:"challenge_rating" json:"challenge_rating"`
	ArmorClass            []ArmorClass  `bson:"armor_class" json:"armor_class"`
	HitPoints             HitPoints     `bson:",inline" json:"hit_points"`
	Speed                 Speed         `bson:"speed" json:"speed"`
	AbilityScores         AbilityScores `bson:",inline" json:"ability_scores"`
	Proficiencies         []Proficiency `bson:"proficiencies" json:"proficiencies"`
	DamageResistances     []string      `bson:"damage_resistances" json:"damage_resistances"`
	DamageVulnerabilities []string      `bson:"damage_vulnerabilities" json:"damage_vulnerabilities"`
	DamageImmunities      []string      `bson:"damage_immunities" json:"damage_immunities"`
	ConditionImmunities   []Reference   `bson:"condition_immunities" json:"condition_immunities"`
	Senses                Senses        `bson:"senses" json:"senses"`
	Languages             string        `bson:"languages" json:"languages"`
	ProficiencyBonus      int32         `bson:"proficiency_bonus" json:"proficiency_bonus"`
	XP                    int64         `bson:"xp" json:"xp"`
	XPInLair              *int64        `bson:"xp_in_lair,omitempty" json:"xp_in_lair,omitempty"`
	SpecialAbilities      *[]Action     `bson:"special_abilities,omitempty" json:"special_abilities,omitempty"`
	Actions               *[]Action     `bson:"actions,omitempty" json:"actions,omitempty"`
	LegendaryActions      *[]Action     `bson:"legendary_actions,omitempty" json:"legendary_actions,omitempty"`
	BonusActions          *[]Action     `bson:"bonus_actions,omitempty" json:"bonus_actions,omitempty"`
	Reactions             *[]Action     `bson:"reactions,omitempty" json:"reactions,omitempty"`
	Gear                  string        `bson:"gear,omitempty" json:"gear,omitempty"`
	Forms                 *[]Reference  `bson:"forms,omitempty" json:"forms,omitempty"`
	Description           Paragraphs    `bson:"description,omitempty" json:"description,omitempty"`
	Image                 string        `bson:"image,omitempty" json:"image,omitempty"`
}

type Monster = MonsterDetail

type AbilityScores struct {
	Strength     int32 `bson:"strength" json:"strength"`
	Dexterity    int32 `bson:"dexterity" json:"dexterity"`
	Constitution int32 `bson:"constitution" json:"constitution"`
	Intelligence int32 `bson:"intelligence" json:"intelligence"`
	Wisdom       int32 `bson:"wisdom" json:"wisdom"`
	Charisma     int32 `bson:"charisma" json:"charisma"`
}

type HitPoints struct {
	Value int32   `bson:"hit_points" json:"value"`
	Dice  string  `bson:"hit_dice" json:"dice"`
	Roll  *string `bson:"hit_points_roll,omitempty" json:"roll,omitempty"`
}

type Speed struct {
	Walk   string `bson:"walk,omitempty" json:"walk,omitempty"`
	Burrow string `bson:"burrow,omitempty" json:"burrow,omitempty"`
	Climb  string `bson:"climb,omitempty" json:"climb,omitempty"`
	Fly    string `bson:"fly,omitempty" json:"fly,omitempty"`
	Hover  bool   `bson:"hover,omitempty" json:"hover,omitempty"`
	Swim   string `bson:"swim,omitempty" json:"swim,omitempty"`
}

type Senses struct {
	Blindsight        string `bson:"blindsight,omitempty" json:"blindsight,omitempty"`
	Darkvision        string `bson:"darkvision,omitempty" json:"darkvision,omitempty"`
	Tremorsense       string `bson:"tremorsense,omitempty" json:"tremorsense,omitempty"`
	Truesight         string `bson:"truesight,omitempty" json:"truesight,omitempty"`
	PassivePerception int32  `bson:"passive_perception" json:"passive_perception"`
}

type Proficiency struct {
	Value       int32     `bson:"value" json:"value"`
	Proficiency Reference `bson:"proficiency" json:"proficiency"`
}

type ArmorClass struct {
	Type        string      `bson:"type,omitempty" json:"type,omitempty"`
	Value       int32       `bson:"value" json:"value"`
	Armor       []Reference `bson:"armor,omitempty" json:"armor,omitempty"`
	Condition   *Reference  `bson:"condition,omitempty" json:"condition,omitempty"`
	Spell       *Reference  `bson:"spell,omitempty" json:"spell,omitempty"`
	Description Paragraphs  `bson:"description,omitempty" json:"description,omitempty"`
}

type Reference struct {
	Slug string `bson:"slug" json:"slug"`
	Name string `bson:"name" json:"name"`
	Note string `bson:"note,omitempty" json:"note,omitempty"`
}

type Action struct {
	ID              string           `bson:"id,omitempty" json:"id,omitempty"`
	Name            string           `bson:"name" json:"name"`
	Description     Paragraphs       `bson:"description" json:"description"`
	MultiattackType string           `bson:"multiattack_type,omitempty" json:"multiattack_type,omitempty"`
	Actions         []ActionCount    `bson:"actions,omitempty" json:"actions,omitempty"`
	ActionOptions   *ActionOptions   `bson:"action_options,omitempty" json:"action_options,omitempty"`
	Options         *ActionOptions   `bson:"options,omitempty" json:"options,omitempty"`
	AttackBonus     *int32           `bson:"attack_bonus,omitempty" json:"attack_bonus,omitempty"`
	Attacks         []Attack         `bson:"attacks,omitempty" json:"attacks,omitempty"`
	Damage          []Damage         `bson:"damage,omitempty" json:"damage,omitempty"`
	DC              *DifficultyClass `bson:"dc,omitempty" json:"dc,omitempty"`
	Usage           *Usage           `bson:"usage,omitempty" json:"usage,omitempty"`
	Spellcasting    *Spellcasting    `bson:"spellcasting,omitempty" json:"spellcasting,omitempty"`
}

type ActionCount struct {
	ActionID   string `bson:"action_id,omitempty" json:"action_id,omitempty"`
	SpellSlug  string `bson:"spell_slug,omitempty" json:"spell_slug,omitempty"`
	ActionName string `bson:"action_name" json:"action_name"`
	Count      string `bson:"count" json:"count"`
	Type       string `bson:"type" json:"type"`
}

type ActionOptions struct {
	Description Paragraphs `bson:"description,omitempty" json:"description,omitempty"`
	Choose      int32      `bson:"choose" json:"choose"`
	Type        string     `bson:"type" json:"type"`
	From        *OptionSet `bson:"from,omitempty" json:"from,omitempty"`
}

type OptionSet struct {
	OptionSetType string         `bson:"option_set_type" json:"option_set_type"`
	Options       []ActionOption `bson:"options" json:"options"`
}

type ActionOption struct {
	ActionID    string           `bson:"action_id,omitempty" json:"action_id,omitempty"`
	SpellSlug   string           `bson:"spell_slug,omitempty" json:"spell_slug,omitempty"`
	OptionType  string           `bson:"option_type" json:"option_type"`
	Description Paragraphs       `bson:"description,omitempty" json:"description,omitempty"`
	ActionName  string           `bson:"action_name,omitempty" json:"action_name,omitempty"`
	Count       string           `bson:"count,omitempty" json:"count,omitempty"`
	Type        string           `bson:"type,omitempty" json:"type,omitempty"`
	Name        string           `bson:"name,omitempty" json:"name,omitempty"`
	DamageDice  string           `bson:"damage_dice,omitempty" json:"damage_dice,omitempty"`
	DamageType  *Reference       `bson:"damage_type,omitempty" json:"damage_type,omitempty"`
	Notes       string           `bson:"notes,omitempty" json:"notes,omitempty"`
	Items       []ActionOption   `bson:"items,omitempty" json:"items,omitempty"`
	Damage      []Damage         `bson:"damage,omitempty" json:"damage,omitempty"`
	DC          *DifficultyClass `bson:"dc,omitempty" json:"dc,omitempty"`
}

type Attack struct {
	Name   string           `bson:"name" json:"name"`
	Damage []Damage         `bson:"damage,omitempty" json:"damage,omitempty"`
	DC     *DifficultyClass `bson:"dc,omitempty" json:"dc,omitempty"`
}

type Damage struct {
	DamageDice string           `bson:"damage_dice,omitempty" json:"damage_dice,omitempty"`
	DamageType *Reference       `bson:"damage_type,omitempty" json:"damage_type,omitempty"`
	Choose     int32            `bson:"choose,omitempty" json:"choose,omitempty"`
	Type       string           `bson:"type,omitempty" json:"type,omitempty"`
	From       *OptionSet       `bson:"from,omitempty" json:"from,omitempty"`
	DC         *DifficultyClass `bson:"dc,omitempty" json:"dc,omitempty"`
}

type DifficultyClass struct {
	DCType      *Reference `bson:"dc_type,omitempty" json:"dc_type,omitempty"`
	DCValue     *int32     `bson:"dc_value,omitempty" json:"dc_value,omitempty"`
	SuccessType string     `bson:"success_type" json:"success_type"`
}

type Usage struct {
	Type        string   `bson:"type" json:"type"`
	Dice        string   `bson:"dice,omitempty" json:"dice,omitempty"`
	MinValue    int32    `bson:"min_value,omitempty" json:"min_value,omitempty"`
	Times       int32    `bson:"times,omitempty" json:"times,omitempty"`
	TimesInLair int32    `bson:"times_in_lair,omitempty" json:"times_in_lair,omitempty"`
	RestTypes   []string `bson:"rest_types,omitempty" json:"rest_types,omitempty"`
}

type Spellcasting struct {
	Ability            *Reference          `bson:"ability,omitempty" json:"ability,omitempty"`
	DC                 int32               `bson:"dc,omitempty" json:"dc,omitempty"`
	Modifier           *int32              `bson:"modifier,omitempty" json:"modifier,omitempty"`
	Level              int32               `bson:"level,omitempty" json:"level,omitempty"`
	School             string              `bson:"school,omitempty" json:"school,omitempty"`
	Slots              map[string]int32    `bson:"slots,omitempty" json:"slots,omitempty"`
	ComponentsRequired *[]string           `bson:"components_required,omitempty" json:"components_required,omitempty"`
	Spells             []SpellcastingSpell `bson:"spells,omitempty" json:"spells,omitempty"`
}

type SpellcastingSpell struct {
	Slug  string `bson:"slug,omitempty" json:"slug,omitempty"`
	Name  string `bson:"name" json:"name"`
	Level int32  `bson:"level" json:"level"`
	Notes string `bson:"notes,omitempty" json:"notes,omitempty"`
	Usage *Usage `bson:"usage,omitempty" json:"usage,omitempty"`
}
