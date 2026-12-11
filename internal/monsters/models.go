package monsters

// MonsterDetail holds the stable typed fields used to classify a monster.
type MonsterDetail struct {
	Slug                  string       `bson:"slug" json:"slug"`
	Name                  string       `bson:"name" json:"name"`
	Size                  string       `bson:"size" json:"size"`
	Type                  string       `bson:"type" json:"type"`
	Subtype               *string      `bson:"subtype,omitempty" json:"subtype,omitempty"`
	ChallengeRating       float64      `bson:"challenge_rating" json:"challenge_rating"`
	ArmorClass            []ArmorClass `bson:"armor_class" json:"armor_class"`
	DamageResistances     []string     `bson:"damage_resistances" json:"damage_resistances"`
	DamageVulnerabilities []string     `bson:"damage_vulnerabilities" json:"damage_vulnerabilities"`
	DamageImmunities      []string     `bson:"damage_immunities" json:"damage_immunities"`
	ConditionImmunities   []string     `bson:"condition_immunities" json:"condition_immunities"`
	Actions               []Action     `bson:"actions" json:"actions"`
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
