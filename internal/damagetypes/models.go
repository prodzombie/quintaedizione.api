package damagetypes

type DamageType struct {
	Slug        string   `json:"slug"`
	Name        string   `json:"name"`
	Description []string `json:"description"`
}
