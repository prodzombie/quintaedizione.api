package search

import (
	"sort"
	"strings"
)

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
	sort.Slice(matches, func(i, j int) bool {
		a, b := matches[i], matches[j]
		aNameMatch := strings.Contains(strings.ToLower(a.Name), fragment)
		bNameMatch := strings.Contains(strings.ToLower(b.Name), fragment)
		if aNameMatch != bNameMatch {
			return aNameMatch
		}
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.Type != b.Type {
			return a.Type < b.Type
		}
		return a.ID < b.ID
	})
	return matches
}
