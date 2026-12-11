package rules

type Reference struct {
	Slug string `json:"slug" bson:"slug"`
	Name string `json:"name" bson:"name"`
}

type Rule struct {
	Slug        string      `json:"slug"`
	Name        string      `json:"name"`
	Description []string    `json:"description,omitempty"`
	Navigation  *Navigation `json:"navigation,omitempty"`
}

type Navigation struct {
	Parent   *Reference   `json:"parent,omitempty"`
	Children *[]Reference `json:"children,omitempty"`
}
