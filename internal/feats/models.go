package feats

type Feat struct {
	Slug          string        `json:"slug" bson:"slug"`
	Name          string        `json:"name" bson:"name"`
	Description   []string      `json:"description" bson:"-"`
	Type          *string       `json:"type,omitempty" bson:"type,omitempty"`
	Repeatable    *string       `json:"repeatable,omitempty" bson:"repeatable,omitempty"`
	Prerequisites *Requirements `json:"prerequisites,omitempty" bson:"-"`
}

type Requirements struct {
	Required *[]Prerequisite      `json:"required,omitempty"`
	Options  *PrerequisiteOptions `json:"options,omitempty"`
}

type Reference struct {
	Slug string `json:"slug" bson:"slug"`
	Name string `json:"name" bson:"name"`
}

type Prerequisite struct {
	AbilityScore *Reference `json:"ability_score,omitempty" bson:"ability_score,omitempty"`
	MinimumScore *int       `json:"minimum_score,omitempty" bson:"minimum_score,omitempty"`
	MinimumLevel *int       `json:"minimum_level,omitempty" bson:"minimum_level,omitempty"`
	FeatureNamed *string    `json:"feature_named,omitempty" bson:"feature_named,omitempty"`
}

type PrerequisiteOptions struct {
	Description *string               `json:"description,omitempty" bson:"desc"`
	Choose      int                   `json:"choose" bson:"choose"`
	Type        string                `json:"type" bson:"type"`
	From        PrerequisiteOptionSet `json:"from" bson:"from"`
}

type PrerequisiteOptionSet struct {
	Type    string               `json:"option_set_type" bson:"option_set_type"`
	Options []PrerequisiteOption `json:"options" bson:"options"`
}

type PrerequisiteOption struct {
	Type         string    `json:"option_type" bson:"option_type"`
	AbilityScore Reference `json:"ability_score" bson:"ability_score"`
	MinimumScore int       `json:"minimum_score" bson:"minimum_score"`
}
