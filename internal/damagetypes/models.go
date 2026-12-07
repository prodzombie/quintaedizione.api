package damagetypes

type DamageType struct {
	Slug string
	Name string

	// 5e uses ordered paragraphs, while 5.5e uses a single text field.
	Paragraphs []string
	Text       *string
}
