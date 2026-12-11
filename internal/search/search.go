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
	Language    string
}

type Segment struct {
	Text  string
	Match bool
}

type Result struct {
	Entry
	Excerpt []Segment
}

// Query searches the supplied catalog entries.
type Query struct {
	entries  []Entry
	language string
}

func New(entries []Entry, language string) *Query {
	return &Query{entries: entries, language: language}
}

// Find returns entries whose names contain the fragment, ignoring case.
func (q *Query) Find(fragment string) []Result {
	var matches []Result
	fragment = strings.ToLower(fragment)
	for _, entry := range q.entries {
		if entry.Language != q.language {
			continue
		}
		nameMatch := strings.Contains(strings.ToLower(entry.Name), fragment)
		if nameMatch || strings.Contains(strings.ToLower(entry.Description), fragment) {
			result := Result{Entry: entry}
			if !nameMatch {
				result.Excerpt = descriptionExcerpt(entry.Description, fragment)
			}
			matches = append(matches, result)
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		a, b := matches[i].Entry, matches[j].Entry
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

func descriptionExcerpt(description, fragment string) []Segment {
	runes := []rune(description)
	fragmentRunes := []rune(fragment)
	matchStart := -1
	for i := 0; i+len(fragmentRunes) <= len(runes); i++ {
		if strings.EqualFold(string(runes[i:i+len(fragmentRunes)]), fragment) {
			matchStart = i
			break
		}
	}
	if matchStart < 0 {
		return nil
	}
	startRune := matchStart
	matchRunes := len(fragmentRunes)
	window := 80
	if matchRunes > window {
		window = matchRunes
	}
	start := startRune - 35
	if start < 0 {
		start = 0
	}
	end := start + window
	if end > len(runes) {
		end = len(runes)
		start = end - window
		if start < 0 {
			start = 0
		}
	}
	matchEnd := startRune + matchRunes
	segments := make([]Segment, 0, 3)
	if start < startRune {
		segments = append(segments, Segment{Text: string(runes[start:startRune])})
	}
	segments = append(segments, Segment{Text: string(runes[startRune:matchEnd]), Match: true})
	if matchEnd < end {
		segments = append(segments, Segment{Text: string(runes[matchEnd:end])})
	}
	return segments
}
