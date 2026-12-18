package search

import (
	"sort"
	"strings"
	"unicode/utf8"
)

const MinimumFragmentCodePoints = 3

// Entry is one catalog record available to the shared search query.
type Entry struct {
	Type                   string
	ID                     string
	ClassSlug              string
	Name                   string
	EnglishName            string
	SpellLevel             *int32
	SpellRange             string
	SpellCastingTime       string
	MonsterArmorClass      *int32
	MonsterHitPoints       *int32
	MonsterChallengeRating *float64
	QuickFacts             []Fact
	Sections               []Section
	Description            string
	Language               string
	Edition                string
}

type Fact struct {
	Label string
	Value string
}

type Section struct {
	ID      string
	Heading string
	Text    string
}

type Segment struct {
	Text  string `json:"text"`
	Match bool   `json:"match"`
}

type Result struct {
	Entry
	Excerpt []Segment
}

// Query searches the supplied catalog entries.
type Query struct {
	entries []indexedEntry
}

type indexedEntry struct {
	entry      Entry
	foldedName string
	foldedDesc string
}

func New(entries []Entry, language string) *Query {
	return NewForEdition(entries, language, "")
}

func NewForEdition(entries []Entry, language, edition string) *Query {
	projection := make([]indexedEntry, 0, len(entries))
	for _, entry := range entries {
		if entry.Language == language && (edition == "" || entry.Edition == edition) {
			projection = append(projection, indexedEntry{
				entry:      entry,
				foldedName: strings.ToLower(entry.Name),
				foldedDesc: strings.ToLower(entry.Description),
			})
		}
	}
	sort.Slice(projection, func(i, j int) bool {
		a, b := projection[i].entry, projection[j].entry
		if a.Name != b.Name {
			return a.Name < b.Name
		}
		if a.Type != b.Type {
			return a.Type < b.Type
		}
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		return a.ClassSlug < b.ClassSlug
	})
	return &Query{entries: projection}
}

// Find returns entries whose names contain the fragment, ignoring case.
func (q *Query) Find(fragment string) []Result {
	const pageSize = 20
	if utf8.RuneCountInString(fragment) < MinimumFragmentCodePoints {
		return []Result{}
	}
	fragment = strings.ToLower(fragment)
	matches := make([]Result, 0, pageSize)
	for _, indexed := range q.entries {
		if strings.Contains(indexed.foldedName, fragment) {
			matches = append(matches, Result{Entry: indexed.entry})
			if len(matches) == pageSize {
				return matches
			}
		}
	}
	for _, indexed := range q.entries {
		if strings.Contains(indexed.foldedName, fragment) || !strings.Contains(indexed.foldedDesc, fragment) {
			continue
		}
		matches = append(matches, Result{Entry: indexed.entry, Excerpt: descriptionExcerpt(indexed.entry.Description, indexed.foldedDesc, fragment)})
		if len(matches) == pageSize {
			break
		}
	}
	return matches
}

func descriptionExcerpt(description, foldedDescription, fragment string) []Segment {
	matchByte := strings.Index(foldedDescription, fragment)
	if matchByte < 0 {
		return nil
	}
	runes := []rune(description)
	startRune := utf8.RuneCountInString(foldedDescription[:matchByte])
	matchRunes := utf8.RuneCountInString(fragment)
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
