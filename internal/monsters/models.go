package monsters

// MonsterDetail holds the stable typed fields used to classify a monster.
type MonsterDetail struct {
	Index                 string        `bson:"index,omitempty" json:"index,omitempty"`
	Slug                  string        `bson:"slug" json:"slug"`
	Name                  string        `bson:"name" json:"name"`
	Size                  string        `bson:"size" json:"size"`
	Type                  string        `bson:"type" json:"type"`
	Subtype               *string       `bson:"subtype,omitempty" json:"subtype,omitempty"`
	Alignment             string        `bson:"alignment" json:"alignment"`
	ChallengeRating       float64       `bson:"challenge_rating" json:"challenge_rating"`
	ArmorClass            []ArmorClass  `bson:"armor_class" json:"armor_class"`
	HitPoints             int32         `bson:"hit_points" json:"hit_points"`
	HitDice               string        `bson:"hit_dice" json:"hit_dice"`
	HitPointsRoll         string        `bson:"hit_points_roll,omitempty" json:"hit_points_roll,omitempty"`
	Speed                 Speed         `bson:"speed" json:"speed"`
	Strength              int32         `bson:"strength" json:"strength"`
	Dexterity             int32         `bson:"dexterity" json:"dexterity"`
	Constitution          int32         `bson:"constitution" json:"constitution"`
	Intelligence          int32         `bson:"intelligence" json:"intelligence"`
	Wisdom                int32         `bson:"wisdom" json:"wisdom"`
	Charisma              int32         `bson:"charisma" json:"charisma"`
	Proficiencies         []Proficiency `bson:"proficiencies" json:"proficiencies"`
	DamageResistances     []string      `bson:"damage_resistances" json:"damage_resistances"`
	DamageVulnerabilities []string      `bson:"damage_vulnerabilities" json:"damage_vulnerabilities"`
	DamageImmunities      []string      `bson:"damage_immunities" json:"damage_immunities"`
	ConditionImmunities   []string      `bson:"condition_immunities" json:"condition_immunities"`
	Senses                Senses        `bson:"senses" json:"senses"`
	Languages             string        `bson:"languages" json:"languages"`
	ProficiencyBonus      int32         `bson:"proficiency_bonus" json:"proficiency_bonus"`
	XP                    int64         `bson:"xp" json:"xp"`
	XPInLair              *int64        `bson:"xp_in_lair,omitempty" json:"xp_in_lair,omitempty"`
	SpecialAbilities      []Action      `bson:"special_abilities,omitempty" json:"special_abilities,omitempty"`
	Actions               []Action      `bson:"actions" json:"actions"`
	LegendaryActions      []Action      `bson:"legendary_actions,omitempty" json:"legendary_actions,omitempty"`
	BonusActions          []Action      `bson:"bonus_actions,omitempty" json:"bonus_actions,omitempty"`
	Reactions             []Action      `bson:"reactions,omitempty" json:"reactions,omitempty"`
	Gear                  string        `bson:"gear,omitempty" json:"gear,omitempty"`
	Forms                 []Reference   `bson:"forms,omitempty" json:"forms,omitempty"`
	Description           string        `bson:"description,omitempty" json:"description,omitempty"`
	Image                 string        `bson:"image,omitempty" json:"image,omitempty"`
	URL                   string        `bson:"url,omitempty" json:"url,omitempty"`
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
	Type        string     `bson:"type,omitempty" json:"type,omitempty"`
	Value       int32      `bson:"value" json:"value"`
	Armor       *Reference `bson:"armor,omitempty" json:"armor,omitempty"`
	Condition   *Reference `bson:"condition,omitempty" json:"condition,omitempty"`
	Spell       *Reference `bson:"spell,omitempty" json:"spell,omitempty"`
	Description string     `bson:"description,omitempty" json:"description,omitempty"`
}

type Reference struct {
	Index string `bson:"index" json:"index"`
	Name  string `bson:"name" json:"name"`
	URL   string `bson:"url" json:"url"`
}

type Action struct {
	Name          string         `bson:"name" json:"name"`
	Description   string         `bson:"description" json:"description"`
	Actions       []ActionCount  `bson:"actions,omitempty" json:"actions,omitempty"`
	ActionOptions *ActionOptions `bson:"action_options,omitempty" json:"action_options,omitempty"`
}

type ActionCount struct {
	ActionName string `bson:"action_name" json:"action_name"`
	Count      string `bson:"count" json:"count"`
	Type       string `bson:"type" json:"type"`
}

type ActionOptions struct {
	Choose int32         `bson:"choose" json:"choose"`
	Type   string        `bson:"type" json:"type"`
	From   []ActionCount `bson:"from" json:"from"`
}

// Monster preserves the edition-specific stat block and nested action mechanics.
type Monster map[string]any
