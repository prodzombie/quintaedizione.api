package equipment

import "context"

type CategoryReference struct {
	Slug string `json:"slug" bson:"slug"`
	Name string `json:"name" bson:"name"`
}

type CategoryMember struct {
	Kind      string            `json:"kind" bson:"kind"`
	Reference CategoryReference `json:"reference" bson:",inline"`
}

type Category struct {
	Slug      string           `json:"slug" bson:"slug"`
	Name      string           `json:"name" bson:"name"`
	Equipment []CategoryMember `json:"equipment" bson:"equipment"`
}

type CategoryReader interface {
	GetCategory(context.Context, string) (*Category, error)
}
