package abilities

type Detail struct {
	Slug string `json:"slug" bson:"slug"`
	Name string `json:"name" bson:"name"`
	// Description is an array in 5e and a string in 5.5e.
	Description  any          `json:"description" bson:"-"`
	FullName     *string      `json:"full_name,omitempty" bson:"full_name,omitempty"`
	Skills       *[]Reference `json:"skills,omitempty" bson:"skills,omitempty"`
	AbilityScore *Reference   `json:"ability_score,omitempty" bson:"ability_score,omitempty"`
}

type Reference struct {
	Slug string `json:"slug" bson:"slug"`
	Name string `json:"name" bson:"name"`
}
