package poisons

type Poison struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Cost        int      `json:"cost"`
	Type        string   `json:"type"`
	Description []string `json:"description"`
}
