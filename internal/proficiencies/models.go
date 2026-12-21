package proficiencies

type Proficiency struct {
	Slug        string       `json:"slug" bson:"slug"`
	Name        string       `json:"name" bson:"name"`
	Type        string       `json:"type" bson:"type"`
	SubjectKind string       `json:"-" bson:"subject_kind,omitempty"`
	Classes     []Reference  `json:"classes" bson:"classes"`
	Races       *[]Reference `json:"races,omitempty" bson:"races,omitempty"`
	Backgrounds *[]Reference `json:"backgrounds,omitempty" bson:"backgrounds,omitempty"`
	Reference   Reference    `json:"reference" bson:"reference"`
}

type Reference struct {
	Slug string `json:"slug" bson:"slug"`
	Name string `json:"name" bson:"name"`
	Kind string `json:"kind,omitempty" bson:"kind,omitempty"`
}
