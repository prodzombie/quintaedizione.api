package http

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

// Cursor is the position of the last item in a list ordered by name and ID.
type Cursor struct {
	Name string `json:"name"`
	ID   string `json:"id"`
}

func ParseCursorListFilter(r *http.Request) (shared.CursorListFilter, error) {
	query := r.URL.Query()
	if query.Has("$offset") {
		return shared.CursorListFilter{}, errors.New("$offset is not supported; use $after")
	}
	list, err := shared.NewListFilterFromRequest(r)
	filter := shared.CursorListFilter{ListFilter: list}
	if err != nil {
		return filter, err
	}
	if query.Has("$after") {
		cursor, err := DecodeCursor(query.Get("$after"))
		if err != nil {
			return filter, err
		}
		filter.After = &shared.ListPosition{Name: cursor.Name, ID: cursor.ID}
	}
	return filter, nil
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
