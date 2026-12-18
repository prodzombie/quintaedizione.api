package classes

// Class holds the normalized SRD data used by the service and response layers.
type Class struct {
	Slug   string
	Name   string
	HitDie int
	ClassFields
	Progression        *Progression
	FeatureDefinitions []Feature
	Events             []ClassEvent
}

const (
	StartingClassEvent   = "starting_class"
	MulticlassEntryEvent = "multiclass_entry"
	ClassLevelEvent      = "class_level"
)

// LevelSpellcasting records totals at a given class level. Slots[0] is the
// number of 1st-level slots. A zero slot count is significant for pact magic.
type LevelSpellcasting struct {
	CantripsKnown  *int  `json:"cantrips_known,omitempty"`
	SpellsKnown    *int  `json:"spells_known,omitempty"`
	PreparedSpells *int  `json:"prepared_spells,omitempty"`
	Slots          []int `json:"slots"`
}

type ClassEvent struct {
	ProficiencyBonus int
	Spellcasting     *LevelSpellcasting
	Type             string
	Level            int
	SubclassSlug     string
	Grants           ClassEventGrants
	Choices          []ClassEventChoice
	Eligibility      *ClassEligibility
}

type ClassEligibility struct {
	Prerequisites       []MultiClassPrerequisite `json:"prerequisites"`
	PrerequisiteOptions *Choice                  `json:"prerequisite_options,omitempty"`
}

type ClassEventGrants struct {
	SavingThrows       []Reference    `json:"saving_throws"`
	Proficiencies      []Reference    `json:"proficiencies"`
	SkillProficiencies []string       `json:"skill_proficiencies"`
	Equipment          []StartingItem `json:"equipment"`
	FeatureIDs         []string       `json:"feature_ids"`
}

type ClassEventChoice struct {
	Pool        string   `json:"pool"`
	Count       int      `json:"count"`
	EligibleIDs []string `json:"eligible_ids"`
	Source      *Choice  `json:"source,omitempty"`
}

type Reference struct {
	Slug string `bson:"slug" json:"slug"`
	Name string `bson:"name" json:"name"`
}

type ClassFields struct {
	SavingThrows             *[]Reference    `bson:"saving_throws" json:"saving_throws,omitempty"`
	Proficiencies            *[]Reference    `bson:"proficiencies" json:"proficiencies,omitempty"`
	ProficiencyChoices       *[]Choice       `bson:"proficiency_choices" json:"proficiency_choices,omitempty"`
	StartingEquipment        *[]StartingItem `bson:"starting_equipment" json:"starting_equipment,omitempty"`
	StartingEquipmentOptions *[]Choice       `bson:"starting_equipment_options" json:"starting_equipment_options,omitempty"`
	PrimaryAbility           *PrimaryAbility `bson:"primary_ability" json:"primary_ability,omitempty"`
	MultiClassing            *MultiClassing  `bson:"multi_classing" json:"multi_classing,omitempty"`
	Spellcasting             *Spellcasting   `bson:"spellcasting" json:"spellcasting,omitempty"`
	Spells                   string          `bson:"spells" json:"spells,omitempty"`
	Subclasses               *[]Reference    `bson:"subclasses" json:"subclasses,omitempty"`
}

type Choice struct {
	Description string    `bson:"desc" json:"desc"`
	Choose      int       `bson:"choose" json:"choose"`
	Type        string    `bson:"type" json:"type"`
	From        OptionSet `bson:"from" json:"from"`
}

type OptionSet struct {
	Type              string     `bson:"option_set_type" json:"option_set_type"`
	Options           *[]Option  `bson:"options" json:"options,omitempty"`
	EquipmentCategory *Reference `bson:"equipment_category" json:"equipment_category,omitempty"`
}

type Option struct {
	Prerequisites *[]OptionPrerequisite `bson:"prerequisites,omitempty" json:"prerequisites,omitempty"`
	Type          string                `bson:"option_type" json:"option_type"`
	Count         int                   `bson:"count" json:"count,omitempty"`
	Item          *Reference            `bson:"item" json:"item,omitempty"`
	Of            *Reference            `bson:"of" json:"of,omitempty"`
	Choice        *Choice               `bson:"choice" json:"choice,omitempty"`
	Items         *[]Option             `bson:"items" json:"items,omitempty"`
	Unit          string                `bson:"unit" json:"unit,omitempty"`
	AbilityScore  *Reference            `bson:"ability_score" json:"ability_score,omitempty"`
	MinimumScore  int                   `bson:"minimum_score" json:"minimum_score,omitempty"`
}

type StartingItem struct {
	Equipment Reference `bson:"equipment" json:"equipment"`
	Quantity  int       `bson:"quantity" json:"quantity"`
}

type OptionPrerequisite struct {
	Type        string    `bson:"type" json:"type"`
	Proficiency Reference `bson:"proficiency" json:"proficiency"`
}

type PrimaryAbility struct {
	Options     *Choice      `bson:"ability_score_options,omitempty" json:"ability_score_options,omitempty"`
	Description string       `bson:"desc" json:"desc"`
	Abilities   *[]Reference `bson:"ability_scores" json:"ability_scores"`
}

type MultiClassing struct {
	Prerequisites       *[]MultiClassPrerequisite `bson:"prerequisites" json:"prerequisites,omitempty"`
	PrerequisiteOptions *Choice                   `bson:"prerequisite_options" json:"prerequisite_options,omitempty"`
	Proficiencies       *[]Reference              `bson:"proficiencies" json:"proficiencies,omitempty"`
	ProficiencyChoices  *[]Choice                 `bson:"proficiency_choices" json:"proficiency_choices,omitempty"`
}

type MultiClassPrerequisite struct {
	AbilityScore Reference `bson:"ability_score" json:"ability_score"`
	MinimumScore int       `bson:"minimum_score" json:"minimum_score"`
}

type Spellcasting struct {
	Level   int                 `bson:"level" json:"level"`
	Ability Reference           `bson:"spellcasting_ability" json:"spellcasting_ability"`
	Info    *[]SpellcastingInfo `bson:"info" json:"info"`
}

type SpellcastingInfo struct {
	Name        string   `bson:"name" json:"name"`
	Description []string `bson:"desc" json:"desc"`
}

type Progression struct {
	Levels     []Level
	Subclasses []Subclass
}

type Level struct {
	Number   int
	Features []Feature
}

// Subclass holds the SRD subclass identity and source properties.
type Subclass struct {
	Slug string
	Name string
	SubclassFields
	Levels []Level
}

type SubclassFields struct {
	Class          Reference          `bson:"class" json:"class,omitempty"`
	Flavor         string             `bson:"subclass_flavor" json:"subclass_flavor,omitempty"`
	Desc           *[]string          `bson:"desc" json:"desc,omitempty"`
	Summary        string             `bson:"summary" json:"summary,omitempty"`
	Description    string             `bson:"description" json:"description,omitempty"`
	Spells         *[]SubclassSpell   `bson:"spells" json:"spells,omitempty"`
	SubclassLevels string             `bson:"subclass_levels" json:"subclass_levels,omitempty"`
	Features       *[]SubclassFeature `bson:"features" json:"features,omitempty"`
}

type SubclassSpell struct {
	Prerequisites *[]SubclassSpellPrerequisite `bson:"prerequisites" json:"prerequisites"`
	Spell         Reference                    `bson:"spell" json:"spell"`
}

type SubclassSpellPrerequisite struct {
	Slug string `bson:"slug" json:"slug"`
	Type string `bson:"type" json:"type"`
	Name string `bson:"name" json:"name"`
}

type SubclassFeature struct {
	Name        string `bson:"name" json:"name"`
	Level       int    `bson:"level" json:"level"`
	Description string `bson:"description" json:"description"`
}
