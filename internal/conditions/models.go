package conditions

type Condition struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Description []string `json:"description"`
}
