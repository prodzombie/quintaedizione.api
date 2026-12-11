package monsters

// MonsterDetail holds the stable typed fields used to classify a monster.
type MonsterDetail struct {
	Slug            string  `bson:"slug" json:"slug"`
	Name            string  `bson:"name" json:"name"`
	Size            string  `bson:"size" json:"size"`
	Type            string  `bson:"type" json:"type"`
	Subtype         *string `bson:"subtype,omitempty" json:"subtype,omitempty"`
	ChallengeRating float64 `bson:"challenge_rating" json:"challenge_rating"`
}

// Monster preserves the edition-specific stat block and nested action mechanics.
type Monster map[string]any
