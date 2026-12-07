package http

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

// Cursor is the position of the last item in a list ordered by name and ID.
type Cursor struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

func (c Cursor) Encode() string {
	// A struct containing only strings can always be marshaled.
	data, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(data)
}

func DecodeCursor(token string) (Cursor, error) {
	var cursor Cursor
	data, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || json.Unmarshal(data, &cursor) != nil || strings.ContainsRune(cursor.Name, 0) ||
		cursor.ID == "" || strings.ContainsRune(cursor.ID, 0) {
		return Cursor{}, errors.New("$after must be a valid cursor")
	}
	return cursor, nil
}
