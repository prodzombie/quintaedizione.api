package mongo

import "time"

// DocumentKey identifies a localized record within its resource collection.
type DocumentKey struct {
	Edition  string `bson:"edition"`
	Language string `bson:"language"`
	Slug     string `bson:"slug"`
}

type Metadata struct {
	SourceRevision string    `bson:"sourceRevision"`
	CreatedAt      time.Time `bson:"createdAt"`
	UpdatedAt      time.Time `bson:"updatedAt"`
}

// Envelope is the shared BSON layout for imported records.
type Envelope[T any] struct {
	ID          string `bson:"_id"`
	DocumentKey `bson:",inline"`
	Metadata    Metadata `bson:"metadata"`
	Data        T        `bson:"data"`
}
