package languages

type Language struct {
	Slug            string    `json:"slug"`
	Name            string    `json:"name"`
	Description     []string   `json:"description,omitempty"`
	Type            *string   `json:"type,omitempty"`
	TypicalSpeakers *[]string `json:"typical_speakers,omitempty"`
	Script          *string   `json:"script,omitempty"`
	IsRare          *bool     `json:"is_rare,omitempty"`
	Note            *string   `json:"note,omitempty"`
}
