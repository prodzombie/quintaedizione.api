package rules

type Reference struct {
	Slug string `json:"slug" bson:"slug"`
	Name string `json:"name" bson:"name"`
}

type Rule struct {
	Slug        string      `json:"slug"`
	Name        string      `json:"name"`
	Description *string     `json:"description,omitempty"`
	Parent      *Reference  `json:"parent,omitempty"`
	Children    []Reference `json:"children,omitempty"`
}
