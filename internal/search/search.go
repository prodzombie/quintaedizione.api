package search

import "strings"

// Entry is one catalog record available to the shared search query.
type Entry struct {
	Type        string
	ID          string
	Name        string
	Description string
}

// Query searches the supplied catalog entries.
type Query struct {
	entries []Entry
}

func New(entries []Entry) *Query {
	return &Query{entries: entries}
}

// Find returns entries whose names contain the fragment, ignoring case.
func (q *Query) Find(fragment string) []Entry {
	var matches []Entry
	fragment = strings.ToLower(fragment)
	for _, entry := range q.entries {
		if strings.Contains(strings.ToLower(entry.Name), fragment) || strings.Contains(strings.ToLower(entry.Description), fragment) {
			matches = append(matches, entry)
		}
	}
	return matches
}
