package monsters

import "go.mongodb.org/mongo-driver/v2/bson"

// Paragraphs accepts the catalog's scalar and array encodings at the storage boundary.
type Paragraphs []string

func (p *Paragraphs) UnmarshalBSONValue(kind byte, data []byte) error {
	value := bson.RawValue{Type: bson.Type(kind), Value: data}
	if text, ok := value.StringValueOK(); ok {
		*p = []string{text}
		return nil
	}
	var paragraphs []string
	if err := value.Unmarshal(&paragraphs); err != nil {
		return err
	}
	*p = paragraphs
	return nil
}
